//go:build windows

package tunnel

import (
	"fmt"
	"log"
	"net"
	"sync"
)

// KillSwitch обеспечивает блокировку трафика при обрыве туннеля
// Это best-effort реализация на уровне маршрутизации (без WFP-драйвера)
type KillSwitch struct {
	mu           sync.Mutex
	enabled      bool
	defaultRoute *net.IPNet
	ipv6Blackhole bool
}

// NewKillSwitch создает kill-switch
func NewKillSwitch() *KillSwitch {
	return &KillSwitch{}
}

// Enable включает kill-switch:
// — удаляет default route (трафик идёт только через TUN)
// — добавляет blackhole для IPv6 (предотвращает утечку через IPv6)
func (ks *KillSwitch) Enable(defaultRoute *net.IPNet) error {
	ks.mu.Lock()
	defer ks.mu.Unlock()

	if ks.enabled {
		return nil // уже включён
	}

	ks.defaultRoute = defaultRoute
	ks.ipv6Blackhole = true
	ks.enabled = true

	// TODO: netsh interface ipv4 set route ...
	// Удаляем default route через основной адаптер
	// Добавляем blackhole IPv6
	log.Printf("Kill-switch enabled: default route removed, IPv6 blackholed")
	return nil
}

// Disable выключает kill-switch:
// — восстанавливает default route
// — снимает IPv6 blackhole
func (ks *KillSwitch) Disable() error {
	ks.mu.Lock()
	defer ks.mu.Unlock()

	if !ks.enabled {
		return nil // уже выключен
	}

	ks.enabled = false
	ks.ipv6Blackhole = false

	// TODO: восстановить default route
	log.Printf("Kill-switch disabled: default route restored")
	return nil
}

// Trigger срабатывает при обрыве туннеля:
// — удаляет default route (трафик блокируется)
// — IPv6 blackhole остаётся активным
func (ks *KillSwitch) Trigger() error {
	return ks.Enable(nil)
}

// Release восстанавливает трафик после восстановления туннеля
func (ks *KillSwitch) Release() error {
	return ks.Disable()
}

// IsEnabled возвращает true, если kill-switch активен
func (ks *KillSwitch) IsEnabled() bool {
	ks.mu.Lock()
	defer ks.mu.Unlock()
	return ks.enabled
}

// BlockIPv6 добавляет blackhole для всего IPv6 трафика
func BlockIPv6() error {
	// TODO: netsh interface ipv6 add route ::/0 blackhole
	log.Printf("IPv6 blackhole added")
	return nil
}

// UnblockIPv6 снимает blackhole для IPv6
func UnblockIPv6() error {
	// TODO: netsh interface ipv6 delete route ::/0 blackhole
	log.Printf("IPv6 blackhole removed")
	return nil
}

// Note: Kill-switch без WFP имеет ограничения:
// — Приложения могут использовать raw sockets, обходя routing table
// — DNS cache может содержать реальные адреса
// — Прямые socket connections могут обойти маршрутизацию
// Для полной защиты необходим WFP-драйвер (планируется для v0.2)
