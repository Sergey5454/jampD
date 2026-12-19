package app

import (
	"encoding/json"
	"sync"
	"time"
)

// ConnectionStatus описывает статус соединения
type ConnectionStatus struct {
	State        AppState    `json:"state"`
	Connected    bool        `json:"connected"`
	Uptime       time.Duration `json:"uptime,omitempty"`
	LastError    string      `json:"last_error,omitempty"`
	BytesIn      uint64      `json:"bytes_in"`
	BytesOut     uint64      `json:"bytes_out"`
	LastConnect  time.Time   `json:"last_connect,omitempty"`
	LastDisconnect time.Time `json:"last_disconnect,omitempty"`
}

// StatusManager управляет статусом соединения
type StatusManager struct {
	mu         sync.RWMutex
	status     ConnectionStatus
	startTime  time.Time
	bytesIn    uint64
	bytesOut   uint64
}

// NewStatusManager создает менеджер статуса
func NewStatusManager() *StatusManager {
	return &StatusManager{
		status: ConnectionStatus{
			State:   StateDisconnected,
			Connected: false,
		},
	}
}

// Update обновляет статус
func (sm *StatusManager) Update(state AppState, err error) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	sm.status.State = state
	sm.status.Connected = state == StateConnected || state == StateReconnecting

	if state == StateConnected {
		sm.startTime = time.Now()
		sm.status.LastConnect = time.Now()
	} else if state == StateDisconnected {
		sm.status.LastDisconnect = time.Now()
	}

	if err != nil {
		sm.status.LastError = err.Error()
	}

	sm.status.Uptime = time.Since(sm.startTime)
}

// RecordBytesIn записывает полученные байты
func (sm *StatusManager) RecordBytesIn(n uint64) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	sm.bytesIn += n
	sm.status.BytesIn = sm.bytesIn
}

// RecordBytesOut записывает отправленные байты
func (sm *StatusManager) RecordBytesOut(n uint64) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	sm.bytesOut += n
	sm.status.BytesOut = sm.bytesOut
}

// GetStatus возвращает текущий статус
func (sm *StatusManager) GetStatus() ConnectionStatus {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	return sm.status
}

// ToJSON сериализует статус в JSON
func (sm *StatusManager) ToJSON() ([]byte, error) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	return json.MarshalIndent(sm.status, "", "  ")
}
