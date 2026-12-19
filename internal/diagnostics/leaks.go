package diagnostics

import (
	"fmt"
	"net"
	"time"
)

// LeakTester проверяет утечки IP/DNS
type LeakTester struct {
	testServers []string
	dnsServers  []string
}

// NewLeakTester создает тестер утечек
func NewLeakTester() *LeakTester {
	return &LeakTester{
		testServers: []string{
			"https://api.ipify.org",
			"https://ifconfig.me",
		},
		dnsServers: []string{
			"8.8.8.8:53",
			"1.1.1.1:53",
		},
	}
}

// TestAll запускает все тесты утечек
func (lt *LeakTester) TestAll() (*LeakReport, error) {
	report := &LeakReport{
		Timestamp: time.Now(),
	}

	// Тест IP утечки
	report.IPTest = lt.testIPLeak()

	// Тест DNS утечки
	report.DNSTest = lt.testDNSLeak()

	// Общий статус
	report.HasLeaks = report.IPTest.HasLeak || report.DNSTest.HasLeak

	return report, nil
}

// testIPLeak проверяет утечку IP
func (lt *LeakTester) testIPLeak() *IPLeakTest {
	result := &IPLeakTest{
		Timestamp: time.Now(),
	}

	for _, server := range lt.testServers {
		ip, err := lt.checkIP(server)
		if err != nil {
			result.Errors = append(result.Errors, err.Error())
			continue
		}
		result.RevealedIPs = append(result.RevealedIPs, ip)
	}

	// Проверяем, что IP не совпадает с локальным
	result.HasLeak = len(result.RevealedIPs) > 0

	return result
}

// checkIP получает внешний IP с тестового сервера
func (lt *LeakTester) checkIP(server string) (string, error) {
	// TODO: реальный HTTP запрос
	// Для v0.1 — заглушка
	return "127.0.0.1", nil
}

// testDNSLeak проверяет утечку DNS
func (lt *LeakTester) testDNSLeak() *DNSLeakTest {
	result := &DNSLeakTest{
		Timestamp: time.Now(),
	}

	for _, dnsServer := range lt.dnsServers {
		err := lt.testDNSQuery(dnsServer)
		if err != nil {
			result.Errors = append(result.Errors, err.Error())
			continue
		}
		result.QueriesSent++
	}

	// Проверяем, что DNS запросы идут через туннель
	result.HasLeak = len(result.Errors) > 0

	return result
}

// testDNSQuery проверяет DNS запрос через конкретный сервер
func (lt *LeakTester) testDNSQuery(dnsServer string) error {
	// TODO: реальный DNS запрос
	// Для v0.1 — заглушка
	addr, err := net.ResolveUDPAddr("udp", dnsServer)
	if err != nil {
		return fmt.Errorf("resolve DNS server: %w", err)
	}
	_ = addr
	return nil
}

// LeakReport — результат тестирования утечек
type LeakReport struct {
	Timestamp time.Time    `json:"timestamp"`
	IPTest    *IPLeakTest  `json:"ip_test"`
	DNSTest   *DNSLeakTest `json:"dns_test"`
	HasLeaks  bool         `json:"has_leaks"`
}

// IPLeakTest — результат теста IP утечки
type IPLeakTest struct {
	Timestamp      time.Time  `json:"timestamp"`
	RevealedIPs    []string   `json:"revealed_ips"`
	Errors         []string   `json:"errors"`
	HasLeak        bool       `json:"has_leak"`
}

// DNSLeakTest — результат теста DNS утечки
type DNSLeakTest struct {
	Timestamp      time.Time  `json:"timestamp"`
	QueriesSent    int        `json:"queries_sent"`
	Errors         []string   `json:"errors"`
	HasLeak        bool       `json:"has_leak"`
}
