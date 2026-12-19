//go:build windows

package tunnel

import (
	"fmt"
	"log"
	"net"
	"sync"
)

// RouteManager управляет таблицей маршрутов для full-tunnel
type RouteManager struct {
	mu          sync.Mutex
	defaultRoute *net.IPNet
	tunAdapter  *WintunAdapter
	serverAddr  *net.IPNet // host-маршрут до сервера (не трогаем)
	routes      []*Route
}

// Route представляет одну запись в таблице маршрутов
type Route struct {
	Dest    *net.IPNet
	NextHop net.IP
	IfIndex uint32
	Metric  int
}

// NewRouteManager создает менеджер маршрутов
func NewRouteManager(tunAdapter *WintunAdapter, serverAddr net.IP) *RouteManager {
	return &RouteManager{
		tunAdapter: tunAdapter,
		routes:     make([]*Route, 0),
	}
}

// SetupFullTunnel настраивает full-tunnel routing:
// — весь трафик → TUN интерфейс
// — host-маршрут до сервера исключается (чтобы туннель не туннелировал сам себя)
func (rm *RouteManager) SetupFullTunnel(serverHostIP net.IP) error {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	// Находим default route
	defaultRoute, err := getDefaultRoute()
	if err != nil {
		return fmt.Errorf("get default route: %w", err)
	}
	rm.defaultRoute = defaultRoute

	// Создаём host-маршрут до сервера (не трогаем)
	serverHost, _ := net.NewIPNet(serverHostIP.String() + "/32")
	rm.serverAddr = serverHost

	// Добавляем default route через TUN
	tunRoute := &Route{
		Dest:    &net.IPNet{IP: net.IPv4zero, Mask: net.CIDRMask(0, 32)},
		NextHop: net.IPv4zero,
		IfIndex: rm.tunAdapter.IfIndex(),
		Metric:  1,
	}
	rm.routes = append(rm.routes, tunRoute)

	// IPv6 default route
	ipv6Zero := net.IPv6zero
	ipv6All, _ := net.NewIPNet("::/0")
	ipv6Route := &Route{
		Dest:    ipv6All,
		NextHop: net.IPv6zero,
		IfIndex: rm.tunAdapter.IfIndex(),
		Metric:  1,
	}
	rm.routes = append(rm.routes, ipv6Route)

	// Применяем маршруты
	if err := rm.applyRoutes(); err != nil {
		return fmt.Errorf("apply routes: %w", err)
	}

	log.Printf("Full-tunnel routing setup: default → TUN (%s), server host excluded", rm.tunAdapter.IfName())
	return nil
}

// TeardownFullTunnel удаляет маршруты full-tunnel
func (rm *RouteManager) TeardownFullTunnel() error {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	if err := rm.removeRoutes(); err != nil {
		return fmt.Errorf("remove routes: %w", err)
	}

	rm.routes = rm.routes[:0]
	log.Printf("Full-tunnel routing removed")
	return nil
}

// applyRoutes применяет все сохранённые маршруты
func (rm *RouteManager) applyRoutes() error {
	for _, route := range rm.routes {
		// TODO: netsh interface ipv4 add route ...
		log.Printf("Add route: %s → ifIndex=%d metric=%d", route.Dest, route.IfIndex, route.Metric)
	}
	return nil
}

// removeRoutes удаляет все сохранённые маршруты
func (rm *RouteManager) removeRoutes() error {
	for _, route := range rm.routes {
		// TODO: netsh interface ipv4 delete route ...
		log.Printf("Delete route: %s → ifIndex=%d", route.Dest, route.IfIndex)
	}
	return nil
}

// getDefaultRoute находит default route
func getDefaultRoute() (*net.IPNet, error) {
	// TODO: получить default route из таблицы маршрутов
	// Для v0.1 — заглушка
	return &net.IPNet{IP: net.IPv4zero, Mask: net.CIDRMask(0, 32)}, nil
}

// IsServerHost проверяет, что IP — это host-адрес сервера (исключение)
func (rm *RouteManager) IsServerHost(ip net.IP) bool {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	return rm.serverAddr != nil && rm.serverAddr.Contains(ip)
}
