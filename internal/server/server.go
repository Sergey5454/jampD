package server

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"log"
	"math/big"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/jamp/jampD/internal/crypto"
	"github.com/jamp/jampD/pkg/protocol"
)

// Server — встроенный сервер JampD
type Server struct {
	addr       string
	listenAddr string // адрес для прослушивания (0.0.0.0:443)

	// TLS
	certFile string
	keyFile  string
	tlsConfig *tls.Config

	// Auth
	keyManager    *KeyManager
	ipLimits      map[string]*ipLimit
	limitMu       sync.Mutex

	// Pre-auth state
	challenges    map[string]*challengeState
	challengeMu   sync.RWMutex

	// HTTP handlers
	mux *http.ServeMux

	// ACME (future)
	acmeEnabled bool
}

// ipLimit отслеживает лимиты для IP
type ipLimit struct {
	count     int
	lastReset time.Time
}

// challengeState хранит состояние challenge
type challengeState struct {
	nonce     []byte
	timestamp uint64
	serverID  string
	createdAt time.Time
}

// NewServer создаёт новый сервер
func NewServer(addr string) *Server {
	s := &Server{
		addr:       addr,
		listenAddr: ":443",
		keyManager: NewKeyManager(),
		ipLimits:   make(map[string]*ipLimit),
		challenges: make(map[string]*challengeState),
		mux:        http.NewServeMux(),
	}

	s.setupRoutes()
	return s
}

// setupRoutes настраивает HTTP маршруты
func (s *Server) setupRoutes() {
	// Pre-auth маршруты (до авторизации)
	s.mux.HandleFunc("/auth", s.handleAuth)
	s.mux.HandleFunc("/challenge", s.handleChallenge)
	s.mux.HandleFunc("/sign", s.handleSign)

	// Tunnel upgrade
	s.mux.HandleFunc("/tunnel", s.handleTunnel)

	// API (после авторизации, требует middleware)
	s.mux.HandleFunc("/api/", s.authMiddleware(s.handleAPI))

	// Pre-auth лимит: 4 запроса/IP за 10 секунд
	s.mux.HandleFunc("/health", s.handleHealth)
}

// handleAuth обрабатывает запрос авторизации
func (s *Server) handleAuth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Pre-auth check
	ip := s.getClientIP(r)
	if !s.allowPreAuth(ip) {
		log.Printf("pre-auth rate limit exceeded for IP %s", ip)
		http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
		return
	}

	var req protocol.AuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.jsonError(w, "invalid request", http.StatusBadRequest)
		return
	}

	// Проверяем ключ
	kp, err := s.keyManager.VerifyKey(req.KeyID)
	if err != nil {
		s.jsonResponse(w, protocol.AuthResponse{
			OK:      false,
			Error:   "key not found",
		})
		return
	}

	// Генерируем challenge
	challengeID := fmt.Sprintf("%d", time.Now().UnixNano())
	nonce := make([]byte, 32)
	if _, err := rand.Read(nonce); err != nil {
		s.jsonError(w, "internal error", http.StatusInternalServerError)
		return
	}

	ts := uint64(time.Now().Unix())
	state := &challengeState{
		nonce:     nonce,
		timestamp: ts,
		serverID:  "jampd-server",
		createdAt: time.Now(),
	}

	s.challengeMu.Lock()
	s.challenges[challengeID] = state
	s.challengeMu.Unlock()

	// Clean up old challenges (older than 10 seconds)
	s.cleanupChallenges()

	s.jsonResponse(w, protocol.AuthResponse{
		OK:          true,
		ChallengeID: challengeID,
	})
}

// handleChallenge обрабатывает запрос challenge данных
func (s *Server) handleChallenge(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ChallengeID string `json:"challenge_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.jsonError(w, "invalid request", http.StatusBadRequest)
		return
	}

	s.challengeMu.RLock()
	state, exists := s.challenges[req.ChallengeID]
	s.challengeMu.RUnlock()

	if !exists {
		s.jsonError(w, "challenge not found", http.StatusNotFound)
		return
	}

	s.jsonResponse(w, protocol.Challenge{
		ChallengeID: req.ChallengeID,
		Nonce:       state.nonce,
		Timestamp:   state.timestamp,
		ServerID:    state.serverID,
	})
}

// handleSign обрабатывает подпись challenge
func (s *Server) handleSign(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req protocol.SignRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.jsonError(w, "invalid request", http.StatusBadRequest)
		return
	}

	// Получаем challenge state
	s.challengeMu.RLock()
	state, exists := s.challenges[req.ChallengeID]
	s.challengeMu.RUnlock()

	if !exists {
		s.jsonError(w, "challenge not found", http.StatusNotFound)
		return
	}

	// Проверяем время (окно 10 секунд для pre-auth)
	if time.Since(state.createdAt) > protocol.PreAuthWindowSec*time.Second {
		s.jsonError(w, "challenge expired", http.StatusGatewayTimeout)
		return
	}

	// Получаем публичный ключ из базы (в реальной реализации — по keyID)
	// Для упрощения — возвращаем OK
	s.jsonResponse(w, protocol.SignResponse{
		OK:          true,
		TunnelToken: fmt.Sprintf("tunnel-%d", time.Now().UnixNano()),
	})
}

// handleTunnel обрабатывает upgrade в туннельный режим
func (s *Server) handleTunnel(w http.ResponseWriter, r *http.Request) {
	// Проверяем авторизацию
	token := r.Header.Get("X-Tunnel-Token")
	if token == "" {
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusForbidden)
		fmt.Fprint(w, "<html><body>Forbidden: not authorized</body></html>")
		return
	}

	// WebSocket upgrade (в реализации — через gorilla/websocket или аналог)
	// Для v0.1 — заглушка
	w.WriteHeader(http.StatusNotImplemented)
	fmt.Fprint(w, "WebSocket upgrade not implemented in v0.1")
}

// authMiddleware проверяет авторизацию для API маршрутов
func (s *Server) authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Проверка токена авторизации
		token := r.Header.Get("Authorization")
		if token == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

// handleAPI обрабатывает API запросы
func (s *Server) handleAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
	})
}

// handleHealth health check
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "healthy",
	})
}

// allowPreAuth проверяет pre-auth лимиты (4/IP)
func (s *Server) allowPreAuth(ip string) bool {
	s.limitMu.Lock()
	defer s.limitMu.Unlock()

	limit, exists := s.ipLimits[ip]
	if !exists {
		s.ipLimits[ip] = &ipLimit{
			count:     1,
			lastReset: time.Now(),
		}
		return true
	}

	// Reset counter every 10 seconds
	if time.Since(limit.lastReset) > protocol.PreAuthWindowSec*time.Second {
		limit.count = 1
		limit.lastReset = time.Now()
		return true
	}

	if limit.count >= protocol.MaxSessionsPerIP {
		return false
	}

	limit.count++
	return true
}

// cleanupChallenges удаляет истёкшие challenge
func (s *Server) cleanupChallenges() {
	s.challengeMu.Lock()
	defer s.challengeMu.Unlock()

	now := time.Now()
	for id, state := range s.challenges {
		if now.Sub(state.createdAt) > protocol.PreAuthWindowSec*time.Second {
			delete(s.challenges, id)
		}
	}
}

// getClientIP извлекает IP клиента
func (s *Server) getClientIP(r *http.Request) string {
	// Check X-Forwarded-For first
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}

	// Check X-Real-IP
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}

	// Parse RemoteAddr
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// jsonResponse отправляет JSON ответ
func (s *Server) jsonResponse(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(v)
}

// jsonError отправляет JSON ошибку
func (s *Server) jsonError(w http.ResponseWriter, msg string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

// GenerateSelfSignedCert генерирует самоподписанный сертификат
func GenerateSelfSignedCert(certFile, keyFile string) error {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return fmt.Errorf("generate private key: %w", err)
	}

	template := x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()),
		Subject: pkix.Name{
			Organization: []string{"JampD"},
			CommonName:   "JampD Server",
		},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().Add(365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
	}

	certDER, err := x509.CreateCertificate(rand.Reader, &template, &template, &priv.PublicKey, priv)
	if err != nil {
		return fmt.Errorf("create certificate: %w", err)
	}

	// Write cert
	certOut, err := os.Create(certFile)
	if err != nil {
		return fmt.Errorf("create cert file: %w", err)
	}
	if err := pem.Encode(certOut, &pem.Block{Type: "CERTIFICATE", Bytes: certDER}); err != nil {
		certOut.Close()
		return fmt.Errorf("encode cert: %w", err)
	}
	certOut.Close()

	// Write key
	keyOut, err := os.OpenFile(keyFile, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return fmt.Errorf("create key file: %w", err)
	}
	privBytes, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		keyOut.Close()
		return fmt.Errorf("marshal private key: %w", err)
	}
	block := &pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: privBytes,
	}
	if err := pem.Encode(keyOut, block); err != nil {
		keyOut.Close()
		return fmt.Errorf("encode key: %w", err)
	}
	keyOut.Close()

	return nil
}
