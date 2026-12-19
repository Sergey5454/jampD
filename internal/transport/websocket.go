package transport

import (
	"fmt"
	"sync"
	"time"

	"github.com/jamp/jampD/pkg/protocol"
)

// WebSocketConnection представляет WebSocket соединение с heartbeat
type WebSocketConnection struct {
	mu           sync.Mutex
	conn         interface{} // uConn или net.Conn
	isConnected  bool
	heartbeat    *HeartbeatManager
	onMessage    func(msg []byte)
	onDisconnect func()
}

// HeartbeatManager управляет ping/pong heartbeat
type HeartbeatManager struct {
	interval time.Duration // ping каждые 30с
	timeout  time.Duration // таймаут pong: 90с
	ticker   *time.Ticker
	stop     chan struct{}
}

// NewHeartbeatManager создаёт менеджер heartbeat
func NewHeartbeatManager() *HeartbeatManager {
	return &HeartbeatManager{
		interval: protocol.HeartbeatInterval * time.Second,
		timeout:  protocol.HeartbeatTimeout * time.Second,
		stop:     make(chan struct{}),
	}
}

// Start запускает heartbeat loop
func (hm *HeartbeatManager) Start() {
	hm.ticker = time.NewTicker(hm.interval)
	go func() {
		for {
			select {
			case <-hm.ticker.C:
				// Отправляем ping
				hm.sendPing()
			case <-hm.stop:
				hm.ticker.Stop()
				return
			}
		}
	}()
}

// Stop останавливает heartbeat
func (hm *HeartbeatManager) Stop() {
	close(hm.stop)
}

// sendPing отправляет ping (заглушка для v0.1)
func (hm *HeartbeatManager) sendPing() {
	// В реализации — отправка WebSocket ping frame
}

// SetInterval устанавливает интервал heartbeat
func (hm *HeartbeatManager) SetInterval(d time.Duration) {
	hm.interval = d
}

// SetTimeout устанавливает таймаут pong
func (hm *HeartbeatManager) SetTimeout(d time.Duration) {
	hm.timeout = d
}

// NewWebSocketConnection создаёт новое WebSocket соединение
func NewWebSocketConnection() *WebSocketConnection {
	return &WebSocketConnection{
		heartbeat: NewHeartbeatManager(),
	}
}

// Connect устанавливает WebSocket соединение
func (ws *WebSocketConnection) Connect(addr string) error {
	ws.mu.Lock()
	defer ws.mu.Unlock()

	// TODO: реальный WebSocket handshake через uTLS
	// Для v0.1 — заглушка
	ws.isConnected = true
	ws.heartbeat.Start()
	return nil
}

// Close закрывает соединение
func (ws *WebSocketConnection) Close() error {
	ws.mu.Lock()
	defer ws.mu.Unlock()

	ws.heartbeat.Stop()
	ws.isConnected = false
	if ws.onDisconnect != nil {
		ws.onDisconnect()
	}
	return nil
}

// Send отправляет сообщение через туннель
func (ws *WebSocketConnection) Send(data []byte) error {
	ws.mu.Lock()
	defer ws.mu.Unlock()

	if !ws.isConnected {
		return fmt.Errorf("connection not established")
	}

	// TODO: реальная отправка через WebSocket
	return nil
}

// SetOnMessage устанавливает обработчик входящих сообщений
func (ws *WebSocketConnection) SetOnMessage(fn func(msg []byte)) {
	ws.onMessage = fn
}

// SetOnDisconnect устанавливает обработчик отключения
func (ws *WebSocketConnection) SetOnDisconnect(fn func()) {
	ws.onDisconnect = fn
}

// IsConnected возвращает true, если соединение активно
func (ws *WebSocketConnection) IsConnected() bool {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	return ws.isConnected
}
