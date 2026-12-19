package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

// handleBackup обрабатывает экспорт/импорт бэкапа
func (s *Server) handleBackup(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.exportBackup(w, r)
	case http.MethodPost:
		s.importBackup(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// exportBackup экспортирует состояние сервера
func (s *Server) exportBackup(w http.ResponseWriter, r *http.Request) {
	backup := map[string]interface{}{
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"keys":      s.keyManager.KeyCount(),
		"version":   "0.1",
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(backup)
}

// importBackup импортирует состояние сервера
func (s *Server) importBackup(w http.ResponseWriter, r *http.Request) {
	// dry_run: если ?dry_run=1 — только валидация, без применения
	dryRun := r.URL.Query().Get("dry_run") == "1"

	if !dryRun {
		// Без dry_run — 409 (conflict)
		http.Error(w, "dry_run required", http.StatusConflict)
		return
	}

	// Валидация бэкапа
	var backup map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&backup); err != nil {
		http.Error(w, "invalid backup", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "valid",
		"message": "backup validated, not applied (dry_run)",
	})
}

// saveBackupToFile сохраняет бэкап в файл
func saveBackupToFile(path string, data interface{}) error {
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal backup: %w", err)
	}

	if err := os.WriteFile(path, jsonData, 0600); err != nil {
		return fmt.Errorf("write backup file: %w", err)
	}
	return nil
}
