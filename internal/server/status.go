package server

import (
	"encoding/json"
	"net/http"
)

// handleStatus возвращает статус соединения и текущее исходящее гео
func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	status := map[string]interface{}{
		"connected":  false,
		"tunnel_up":  false,
		"geo":        map[string]string{},
		"uptime":     0,
		"last_error": "",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}
