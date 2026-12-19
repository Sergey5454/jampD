package server

import (
	"bufio"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"log"
	"math/big"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/jamp/jampD/internal/crypto"
	"github.com/jamp/jampD/pkg/protocol"
)

// ServerConfig конфигурация сервера
type ServerConfig struct {
	ConfigPath string `json:"config_path"` // путь к server.json
	ListenAddr string `json:"listen_addr"` // :443
	ServerID   string `json:"server_id"`   // уникальный ID сервера
	ACMEDomain string `json:"acme_domain"` // домен для ACME (пусто = self-signed)
}

// Server — встроенный сервер JampD
type Server struct {
	config         ServerConfig
	keyManager     *KeyManager
	challengeStore *ChallengeStore
	ipLimits       *IPLimiter
	tlsConfig      *tls.Config
	certFile       string
	keyFile        string
	mux            *http.ServeMux
	geoManager     *GeoManager
	statusMgr      *StatusManager
}

// NewServer создает сервер с конфигурацией
func NewServer(config ServerConfig) (*Server, error) {
	if config.ListenAddr == "" {
		config.ListenAddr = ":443"
	}
	if config.ServerID == "" {
		config.ServerID = fmt.Sprintf("jampd-%d", time.Now().UnixNano())
	}

	s := &Server{
		config:         config,
		keyManager:     NewKeyManager(),
		challengeStore: NewChallengeStore(),
		ipLimits:       NewIPLimiter(),
		mux:            http.NewServeMux(),
		geoManager:     NewGeoManager(),
		statusMgr:      NewStatusManager(),
	}

	// Определяем пути к сертификатам
	s.certFile = "server.crt"
	s.keyFile = "server.key"
	if _, err := os.Stat("/etc/jampd/"); err == nil {
		s.certFile = "/etc/jampd/server.crt"
		s.keyFile = "/etc/jampd/server.key"
	}

	// Загрузка ключей из keys.json
	if err := s.loadKeys(); err != nil {
		log.Printf("No keys loaded (will be added at runtime): %v", err)
	}

	// Генерация самоподписанного сертификата
	if err := s.generateSelfSignedCert(); err != nil {
		return nil, fmt.Errorf("generate cert: %w", err)
	}

	// Настройка TLS
	s.tlsConfig = &tls.Config{
		CurvePreferences: []tls.CurveID{tls.CurveP256},
		MinVersion:       tls.VersionTLS13,
		CipherSuites: []uint16{
			tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256,
			tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
		},
		NextProtos: []string{"h2", "http/1.1"},
	}

	s.setupRoutes()
	return s, nil
}

// setupRoutes настраивает HTTP маршруты
func (s *Server) setupRoutes() {
	// Pre-auth маршруты
	s.mux.HandleFunc("/auth", s.authMiddleware(s.handleAuth))
	s.mux.HandleFunc("/challenge", s.authMiddleware(s.handleChallenge))
	s.mux.HandleFunc("/sign", s.authMiddleware(s.handleSign))

	// Tunnel upgrade — без auth middleware, требует token
	s.mux.HandleFunc("/tunnel", s.handleTunnel)

	// API (после авторизации)
	s.mux.HandleFunc("/api/", s.authMiddleware(s.handleAPI))

	// Health check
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
	if !s.ipLimits.Allow(ip) {
		log.Printf("pre-auth rate limit exceeded for IP %s", ip)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)
		json.NewEncoder(w).Encode(map[string]string{"error": "rate limit exceeded"})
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
			Error:   "key not found or inactive",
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
	s.challengeStore.Set(challengeID, &ChallengeEntry{
		nonce:     nonce,
		timestamp: ts,
		keyID:     req.KeyID,
		pubKey:    kp.PublicKey,
		createdAt: time.Now(),
	})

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

	entry := s.challengeStore.Get(req.ChallengeID)
	if entry == nil {
		s.jsonError(w, "challenge not found", http.StatusNotFound)
		return
	}

	s.jsonResponse(w, protocol.Challenge{
		ChallengeID: req.ChallengeID,
		Nonce:       entry.nonce,
		Timestamp:   entry.timestamp,
		ServerID:    s.config.ServerID,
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

	entry := s.challengeStore.Get(req.ChallengeID)
	if entry == nil {
		s.jsonError(w, "challenge not found", http.StatusNotFound)
		return
	}

	// Проверяем время (окно 10 секунд для pre-auth)
	if time.Since(entry.createdAt) > protocol.PreAuthWindowSec*time.Second {
		s.jsonError(w, "challenge expired", http.StatusGatewayTimeout)
		return
	}

	// Проверяем подпись
	valid, err := crypto.VerifyChallenge(entry.pubKey, req.Signature, entry.nonce, entry.timestamp, s.config.ServerID)
	if err != nil {
		s.jsonError(w, "verification error", http.StatusInternalServerError)
		return
	}

	if !valid {
		s.jsonResponse(w, protocol.SignResponse{
			OK:    false,
			Error: "invalid signature",
		})
		return
	}

	// Генерируем tunnel token
	token := fmt.Sprintf("tunnel-%d-%s", time.Now().UnixNano(), entry.keyID)

	s.jsonResponse(w, protocol.SignResponse{
		OK:          true,
		TunnelToken: token,
	})
}

// handleTunnel обрабатывает WebSocket upgrade
func (s *Server) handleTunnel(w http.ResponseWriter, r *http.Request) {
	token := r.Header.Get("X-Tunnel-Token")
	if token == "" {
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusForbidden)
		fmt.Fprint(w, "<html><body>Forbidden: not authorized</body></html>")
		return
	}

	// Парсим токен: tunnel-{timestamp}-{keyID}
	parts := strings.SplitN(token, "-", 3)
	if len(parts) < 3 || parts[0] != "tunnel" {
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusForbidden)
		fmt.Fprint(w, "<html><body>Forbidden: invalid token</body></html>")
		return
	}

	keyID := parts[2]

	// Проверяем ключ
	_, err := s.keyManager.VerifyKey(keyID)
	if err != nil {
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusForbidden)
		fmt.Fprint(w, "<html><body>Forbidden: key not found</body></html>")
		return
	}

	// WebSocket upgrade
	upgrader := http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Hijack connection
			conn, bufrw := hijackConnection(w)
			if conn == nil {
				return
			}

			// Отправляем 101 Switching Protocols
			bufrw.WriteString("HTTP/1.1 101 Switching Protocols\r\n")
			bufrw.WriteString("Upgrade: websocket\r\n")
			bufrw.WriteString("Connection: Upgrade\r\n")
			bufrw.WriteString("\r\n")
			bufrw.Flush()

			log.Printf("WebSocket tunnel opened for key %s", keyID)

			// TODO: туннельный режим — чтение/запись бинарных кадров
			// Для v0.1 — просто держим соединение открытым
			go func() {
				time.Sleep(30 * time.Second)
				conn.Close()
			}()
		}),
	}

	// Читаем request body (если есть)
	if r.Body != nil {
		r.Body.Read(make([]byte, 1)) // игнорируем
	}

	// Выполняем upgrade
	upgrader.Handler.ServeHTTP(w, r)
}

// authMiddleware проверяет авторизацию для API маршрутов
func (s *Server) authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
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
	path := strings.TrimPrefix(r.URL.Path, "/api/")

	switch path {
	case "status":
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(s.statusMgr.GetStatus())
	case "geo":
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(s.geoManager.GetProfile())
	case "backup":
		s.handleBackup(w, r)
	default:
		http.Error(w, "not found", http.StatusNotFound)
	}
}

// handleHealth health check
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
}

// getClientIP извлекает IP клиента
func (s *Server) getClientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		return strings.Split(xff, ",")[0]
	}
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}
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

// generateSelfSignedCert генерирует самоподписанный сертификат
func (s *Server) generateSelfSignedCert() error {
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
	certOut, err := os.Create(s.certFile)
	if err != nil {
		return fmt.Errorf("create cert file: %w", err)
	}
	pem.Encode(certOut, &pem.Block{Type: "CERTIFICATE", Bytes: certDER})
	certOut.Close()

	// Write key
	keyOut, err := os.OpenFile(s.keyFile, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return fmt.Errorf("create key file: %w", err)
	}
	privBytes, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		keyOut.Close()
		return fmt.Errorf("marshal private key: %w", err)
	}
	pem.Encode(keyOut, &pem.Block{Type: "PRIVATE KEY", Bytes: privBytes})
	keyOut.Close()

	log.Printf("Self-signed certificate generated: %s, %s", s.certFile, s.keyFile)
	return nil
}

// loadKeys загружает ключи из keys.json
func (s *Server) loadKeys() error {
	// keys.json должен быть в /etc/jampd/ или текущем каталоге
	keysPath := "keys.json"
	if _, err := os.Stat("/etc/jampd/keys.json"); err == nil {
		keysPath = "/etc/jampd/keys.json"
	}

	data, err := os.ReadFile(keysPath)
	if err != nil {
		return err
	}

	// keys.json: {"keys": [{"key_id": "...", "public_key": "...", "active": true}]}
	var keysData struct {
		Keys []struct {
			KeyID    string `json:"key_id"`
			PubKey   string `json:"public_key"`
			Active   bool   `json:"active"`
		} `json:"keys"`
	}

	if err := json.Unmarshal(data, &keysData); err != nil {
		return err
	}

	for _, kd := range keysData.Keys {
		if !kd.Active {
			continue
		}
		pubKeyBytes, err := base64.StdEncoding.DecodeString(kd.PubKey)
		if err != nil {
			continue
		}
		kp := &crypto.KeyPair{
			KeyID:    kd.KeyID,
			PublicKey: pubKeyBytes,
		}
		s.keyManager.RegisterKey(kp)
	}

	log.Printf("Loaded %d keys from %s", len(keysData.Keys), keysPath)
	return nil
}

// Start запускает сервер
func (s *Server) Start() error {
	log.Printf("JampD Server starting on %s", s.config.ListenAddr)
	log.Printf("Server ID: %s", s.config.ServerID)

	// Настройка ACME (если домен указан)
	if err := s.SetupACME(); err != nil {
		log.Printf("ACME setup warning: %v", err)
	}

	// Cleanup expired challenges periodically
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		for range ticker.C {
			s.challengeStore.Cleanup()
			s.ipLimits.Cleanup()
		}
	}()

	return http.ListenAndServeTLS(
		s.config.ListenAddr,
		s.certFile,
		s.keyFile,
		s.mux,
	)
}

// Stop останавливает сервер
func (s *Server) Stop() {
	log.Println("JampD Server stopped")
}

// hijackConnection выполняет HTTP hijack для WebSocket
func hijackConnection(w http.ResponseWriter) (net.Conn, *bufio.ReadWriter) {
	hj, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "server doesn't support hijacking", http.StatusInternalServerError)
		return nil, nil
	}

	conn, bufrw, err := hj.Hijack()
	if err != nil {
		http.Error(w, fmt.Sprintf("hijacking failed: %v", err), http.StatusInternalServerError)
		return nil, nil
	}

	return conn, bufrw
}
