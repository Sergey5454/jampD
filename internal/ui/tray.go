//go:build windows

package ui

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"sync"
	// systray — используется для трей-иконки
	// go get github.com/getlantern/systray
)

// TrayManager управляет иконкой в трее
type TrayManager struct {
	mu       sync.Mutex
	isRunning bool
	menuItems map[string]*systray.MenuItem
}

// NewTrayManager создает менеджер трея
func NewTrayManager() *TrayManager {
	return &TrayManager{
		menuItems: make(map[string]*systray.MenuItem),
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

// getIcon возвращает иконку для трея (простой квадрат)
func getIcon() []byte {
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	draw.Draw(img, img.Bounds(), &image.Uniform{C: color.White}, image.Point{}, draw.Src)
	buf, err := png.EncodeToPNG(img)
	if err != nil {
		return []byte{}
	}
	return buf
}


