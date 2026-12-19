package server

import (
	"sync"
	"time"
)

// ServerStatus описывает статус сервера
type ServerStatus struct {
	ConnectedClients int       `json:"connected_clients"`
	Uptime           string    `json:"uptime"`
	ListenAddr       string    `json:"listen_addr"`
	ServerID         string    `json:"server_id"`
	LastError        string    `json:"last_error,omitempty"`
	KeyCount         int       `json:"key_count"`
	StartTime        time.Time `json:"start_time"`
}

// StatusManager управляет статусом сервера
type StatusManager struct {
	mu        sync.RWMutex
	status    ServerStatus
	startTime time.Time
}

// NewStatusManager создает менеджер статуса
func NewStatusManager() *StatusManager {
	return &StatusManager{
		startTime: time.Now(),
	}
}

// Update обновляет статус
func (sm *StatusManager) Update(keyCount int) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	sm.status.KeyCount = keyCount
	sm.status.StartTime = sm.startTime
	sm.status.Uptime = time.Since(sm.startTime).String()
}

// GetStatus возвращает текущий статус
func (sm *StatusManager) GetStatus() ServerStatus {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	return sm.status
}
