//go:build windows

package ui

import (
	"log"
	"sync"
	// systray — используется для трей-иконки
	// go get github.com/getlantern/systray
)

// TrayManager управляет иконкой в трее
type TrayManager struct {
	mu        sync.Mutex
	isRunning bool
	menuItems map[string]interface{}
}

// NewTrayManager создает менеджер трея
func NewTrayManager() *TrayManager {
	return &TrayManager{
		menuItems: make(map[string]interface{}),
	}
}

// Start запускает трей-иконку
// TODO: реализовать с github.com/getlantern/systray
func (tm *TrayManager) Start(onConnect, onDisconnect, onQuit func()) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	tm.isRunning = true
	log.Println("Tray started (stub - systray not available)")
	return nil
}

// UpdateState обновляет состояние трей-иконки
func (tm *TrayManager) UpdateState(connected bool) {
	log.Printf("Tray state: connected=%v", connected)
}

// SetStatus устанавливает статус в тултип
func (tm *TrayManager) SetStatus(status string) {
	log.Printf("Tray status: %s", status)
}

// getIcon возвращает иконку для трея (заглушка)
func getIcon() []byte {
	// TODO: реальный PNG
	return []byte{}
}


