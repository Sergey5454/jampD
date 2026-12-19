//go:build windows

package tunnel

import (
	"fmt"
	"log"
	"net"
	"sync"
	"time"
)

// DNSProxy — локальный DNS-прокси, который перехватывает UDP:53
// и перенаправляет запросы через туннель
type DNSProxy struct {
	mu          sync.Mutex
	listener    *net.UDPConn
	isRunning   bool
	forwardAddr string // адрес DNS-сервера через туннель
	timeout     time.Duration
}

// NewDNSProxy создает DNS-прокси
func NewDNSProxy(forwardAddr string) *DNSProxy {
	return &DNSProxy{
		forwardAddr: forwardAddr,
		timeout:     5 * time.Second,
	}
}

// Start запускает DNS-прокси на localhost:53
func (dp *DNSProxy) Start() error {
	dp.mu.Lock()
	defer dp.mu.Unlock()

	if dp.isRunning {
		return nil // уже запущен
	}

	addr := &net.UDPAddr{
		IP:   net.IPv4(127, 0, 0, 1),
		Port: 53,
	}

	listener, err := net.ListenUDP("udp", addr)
	if err != nil {
		return fmt.Errorf("listen UDP 53: %w", err)
	}

	dp.listener = listener
	dp.isRunning = true

	go dp.run()
	log.Printf("DNS proxy started on %s", addr.String())
	return nil
}

// Stop останавливает DNS-прокси
func (dp *DNSProxy) Stop() error {
	dp.mu.Lock()
	defer dp.mu.Unlock()

	if !dp.isRunning {
		return nil
	}

	if dp.listener != nil {
		dp.listener.Close()
	}
	dp.isRunning = false
	log.Printf("DNS proxy stopped")
	return nil
}

// run — основной цикл DNS-прокси
func (dp *DNSProxy) run() {
	buf := make([]byte, 65535)

	for {
		n, remoteAddr, err := dp.listener.ReadFromUDP(buf)
		if err != nil {
			if !dp.isRunning {
				return
			}
			log.Printf("DNS proxy read error: %v", err)
			continue
		}

		// Перенаправляем запрос через туннель
		go dp.forward(buf[:n], remoteAddr)
	}
}

// forward перенаправляет DNS-запрос через туннель
func (dp *DNSProxy) forward(query []byte, remoteAddr *net.UDPAddr) {
	// TODO: отправить query через туннель на сервер
	// Сервер выполнит DNS-запрос и вернёт ответ
	// Для v0.1 — заглушка

	log.Printf("DNS forward: %d bytes from %s (not implemented in v0.1)", len(query), remoteAddr)

	// В реальной реализации:
	// 1. Отправить query через WebSocket туннель
	// 2. Получить ответ от сервера
	// 3. Вернуть ответ клиенту
}

// IsRunning возвращает true, если прокси активен
func (dp *DNSProxy) IsRunning() bool {
	dp.mu.Lock()
	defer dp.mu.Unlock()
	return dp.isRunning
}
