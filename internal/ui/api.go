package ui

import (
	"encoding/json"
	"net/http"

	"github.com/jamp/jampD/internal/app"
)

// API — внутренний API панели управления
type API struct {
	app *app.App
}

// NewAPI создает API handler
func NewAPI(a *app.App) *API {
	return &API{app: a}
}

// Handle обрабатывает запросы внутреннего API
func (api *API) Handle(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.URL.Path {
	case "/api/status":
		api.handleStatus(w, r)
	case "/api/connect":
		api.handleConnect(w, r)
	case "/api/disconnect":
		api.handleDisconnect(w, r)
	case "/api/logs":
		api.handleLogs(w, r)
	case "/api/diagnostics":
		api.handleDiagnostics(w, r)
	default:
		http.Error(w, "not found", http.StatusNotFound)
	}
}

// handleStatus возвращает статус соединения
func (api *API) handleStatus(w http.ResponseWriter, r *http.Request) {
	status := app.ConnectionStatus{
		State:   api.app.GetState(),
		Connected: api.app.IsConnected(),
	}
	json.NewEncoder(w).Encode(status)
}

// handleConnect обрабатывает запрос подключения
func (api *API) handleConnect(w http.ResponseWriter, r *http.Request) {
	// TODO: реальный connect
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "connecting"})
}

// handleDisconnect обрабатывает запрос отключения
func (api *API) handleDisconnect(w http.ResponseWriter, r *http.Request) {
	// TODO: реальный disconnect
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "disconnecting"})
}

// handleLogs возвращает последние логи
func (api *API) handleLogs(w http.ResponseWriter, r *http.Request) {
	// TODO: реальные логи
	json.NewEncoder(w).Encode(map[string]interface{}{
		"logs": []string{},
	})
}

// handleDiagnostics возвращает результаты диагностики
func (api *API) handleDiagnostics(w http.ResponseWriter, r *http.Request) {
	// TODO: реальная диагностика
	json.NewEncoder(w).Encode(map[string]interface{}{
		"ping":      0,
		"packet_loss": 0.0,
		"speed":     0,
	})
}
