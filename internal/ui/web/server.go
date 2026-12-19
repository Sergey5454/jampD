package web

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

//go:embed static
var staticFS embed.FS

// Server — встроенный веб-сервер для локальной панели управления
type Server struct {
	addr string
	mux  *http.ServeMux
}

// NewServer создает веб-сервер панели
func NewServer(addr string) *Server {
	return &Server{
		addr: addr,
		mux:  http.NewServeMux(),
	}
}

// Start запускает веб-сервер
func (s *Server) Start() error {
	// Static files
	static, err := fs.Sub(staticFS, "static")
	if err != nil {
		return err
	}
	s.mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(static))))

	// Index page
	s.mux.HandleFunc("/", s.handleIndex)

	// API endpoints
	s.mux.HandleFunc("/api/", s.handleAPI)

	server := &http.Server{
		Addr:    s.addr,
		Handler: s.mux,
	}

	return server.ListenAndServe()
}

// handleIndex возвращает index.html
func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	data, err := staticFS.ReadFile("static/index.html")
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(data)
}

// handleAPI обрабатывает API запросы панели
func (s *Server) handleAPI(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/")

	switch path {
	case "status":
		s.handleAPIStatus(w, r)
	case "connect":
		s.handleAPIConnect(w, r)
	case "disconnect":
		s.handleAPIDisconnect(w, r)
	default:
		http.Error(w, "not found", http.StatusNotFound)
	}
}

// handleAPIStatus возвращает статус соединения
func (s *Server) handleAPIStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"connected":false,"state":"disconnected"}`))
}

// handleAPIConnect обрабатывает запрос подключения
func (s *Server) handleAPIConnect(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"connecting"}`))
}

// handleAPIDisconnect обрабатывает запрос отключения
func (s *Server) handleAPIDisconnect(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"disconnecting"}`))
}
