//go:build windows

package tunnel

import (
	"fmt"
	"log"
	"sync"
	"syscall"
	"unsafe"
)

// WintunAdapter представляет TUN адаптер через Wintun
type WintunAdapter struct {
	mu        sync.Mutex
	handle    uintptr
	ifIndex   uint32
	ifName    string
	mtu       int
	rxQueue   chan []byte
	txQueue   chan []byte
	stopChan  chan struct{}
	isRunning bool
}

// NewWintunAdapter создает новый Wintun адаптер
func NewWintunAdapter(name string) (*WintunAdapter, error) {
	// TODO: реальный вызов WintunCreateAdapter
	// Для v0.1 — заглушка
	tun := &WintunAdapter{
		ifName:    name,
		mtu:       1500,
		rxQueue:   make(chan []byte, 1024),
		txQueue:   make(chan []byte, 1024),
		stopChan:  make(chan struct{}),
	}
	log.Printf("Wintun adapter created: %s (MTU: %d)", name, tun.mtu)
	return tun, nil
}

// Open открывает адаптер
func (t *WintunAdapter) Open() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	// TODO: WintunOpenAdapter
	// Для v0.1 — заглушка
	t.isRunning = true
	log.Printf("Wintun adapter opened: %s", t.ifName)
	return nil
}

// Close закрывает адаптер
func (t *WintunAdapter) Close() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.isRunning {
		return nil
	}

	close(t.stopChan)
	t.isRunning = false
	log.Printf("Wintun adapter closed: %s", t.ifName)
	return nil
}

// Read читает пакет из TUN интерфейса
func (t *WintunAdapter) Read() ([]byte, error) {
	select {
	case pkt := <-t.rxQueue:
		return pkt, nil
	case <-t.stopChan:
		return nil, fmt.Errorf("adapter closed")
	}
}

// Write пишет пакет в TUN интерфейс
func (t *WintunAdapter) Write(data []byte) error {
	select {
	case t.txQueue <- data:
		return nil
	case <-t.stopChan:
		return fmt.Errorf("adapter closed")
	}
}

// SetMTU устанавливает MTU интерфейса
func (t *WintunAdapter) SetMTU(mtu int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.mtu = mtu
}

// MTU возвращает текущий MTU
func (t *WintunAdapter) MTU() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.mtu
}

// IfName возвращает имя интерфейса
func (t *WintunAdapter) IfName() string {
	return t.ifName
}

// IfIndex возвращает индекс интерфейса
func (t *WintunAdapter) IfIndex() uint32 {
	return t.ifIndex
}

// IsRunning возвращает true, если адаптер активен
func (t *WintunAdapter) IsRunning() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.isRunning
}

// StartLoop запускает цикл чтения/записи
func (t *WintunAdapter) StartLoop(readHandler func([]byte), writeHandler func([]byte)) error {
	t.mu.Lock()
	if t.isRunning {
		t.mu.Unlock()
		return fmt.Errorf("adapter already running")
	}
	t.isRunning = true
	t.mu.Unlock()

	go func() {
		for {
			select {
			case <-t.stopChan:
				return
			case pkt := <-t.rxQueue:
				if readHandler != nil {
					readHandler(pkt)
				}
			}
		}
	}()

	go func() {
		for {
			select {
			case <-t.stopChan:
				return
			case pkt := <-t.txQueue:
				if writeHandler != nil {
					writeHandler(pkt)
				}
			}
		}
	}()

	return nil
}

// Wintun DLL функции (заглушки для v0.1)
var (
	modwintun    uintptr
	wintunCreate uintptr
	wintunOpen   uintptr
)

func init() {
	// TODO: загрузить wintun.dll
	// modwintun = syscall.LoadLibrary("wintun.dll")
	// wintunCreate = syscall.GetProcAddress(modwintun, "WintunCreateAdapter")
	// wintunOpen = syscall.GetProcAddress(modwintun, "WintunOpenAdapter")
}

// WintunCreateAdapter вызывает WintunCreateAdapter (Windows TUN driver)
func WintunCreateAdapter(name, tunnelType, requestedID string) (uintptr, error) {
	// TODO: реальный вызов
	return 0, fmt.Errorf("WintunCreateAdapter not implemented in v0.1")
}

// WintunOpenAdapter вызывает WintunOpenAdapter
func WintunOpenAdapter(name string) (uintptr, error) {
	// TODO: реальный вызов
	return 0, fmt.Errorf("WintunOpenAdapter not implemented in v0.1")
}

// WintunCloseAdapter вызывает WintunCloseAdapter
func WintunCloseAdapter(handle uintptr) {
	// TODO: реальный вызов
}

// WintunReleaseReceivePacket вызывает WintunReleaseReceivePacket
func WintunReleaseReceivePacket(handle uintptr, packet uintptr) {
	// TODO: реальный вызов
}

// WintunReceivePacket вызывает WintunReceivePacket
func WintunReceivePacket(handle uintptr, packet **uintptr, bytesWritten *uint32) bool {
	// TODO: реальный вызов
	return false
}

// WintunSendPacket вызывает WintunSendPacket
func WintunSendPacket(handle uintptr, packet uintptr, bytesWritten uint32) error {
	// TODO: реальный вызов
	return fmt.Errorf("WintunSendPacket not implemented in v0.1")
}
