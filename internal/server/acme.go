package server

import (
	"crypto/tls"
	"log"
	"net/http"
	"os"

	"golang.org/x/crypto/acme/autocert"
)

// ACMEManager управляет авто-получением сертификатов Let's Encrypt
type ACMEManager struct {
	domain string
	cache  string
	mgr    *autocert.Manager
}

// NewACMEManager создает менеджер ACME
func NewACMEManager(domain, cacheDir string) *ACMEManager {
	return &ACMEManager{
		domain: domain,
		cache:  cacheDir,
	}
}

// Enable включает ACME авто-получение сертификатов
func (am *ACMEManager) Enable() error {
	if am.domain == "" {
		log.Println("ACME disabled: no domain specified")
		return nil
	}

	am.mgr = &autocert.Manager{
		Prompt: autocert.AcceptTOS,
		Cache:  autocert.DirCache(am.cache),
		HostPolicy: autocert.HostWhitelist(am.domain),
	}

	log.Printf("ACME enabled for domain: %s", am.domain)
	log.Printf("Certificates will be cached in: %s", am.cache)
	return nil
}

// GetTLSConfig возвращает TLS конфигурацию с ACME
func (am *ACMEManager) GetTLSConfig() *tls.Config {
	if am.mgr == nil {
		return nil
	}

	return &tls.Config{
		GetCertificate: am.mgr.GetCertificate,
		NextProtos:     []string{"h2", "http/1.1", "acme-tls/1"},
	}
}

// GetHTTPHandler возвращает HTTP handler для ACME HTTP-01 challenge
func (am *ACMEManager) GetHTTPHandler() http.Handler {
	if am.mgr == nil {
		return nil
	}
	return am.mgr.HTTPHandler(nil)
}

// StartACMEHTTP запускает HTTP сервер на порту 80 для ACME HTTP-01 challenge
func (am *ACMEManager) StartACMEHTTP() error {
	if am.mgr == nil {
		return nil
	}

	go func() {
		log.Println("ACME HTTP-01 listener on :80")
		if err := http.ListenAndServe(":80", am.GetHTTPHandler()); err != nil {
			log.Printf("ACME HTTP server error: %v", err)
		}
	}()

	return nil
}

// IsEnabled возвращает true, если ACME включен
func (am *ACMEManager) IsEnabled() bool {
	return am.mgr != nil
}

// SetupACME настраивает ACME в сервере
func (s *Server) SetupACME() error {
	if s.config.ACMEDomain == "" {
		log.Println("ACME: no domain, using self-signed certificate")
		return nil
	}

	// Определяем кэш сертификатов
	cacheDir := "cache"
	if _, err := os.Stat("/etc/jampd/"); err == nil {
		cacheDir = "/etc/jampd/acme-cache"
	}

	am := NewACMEManager(s.config.ACMEDomain, cacheDir)
	if err := am.Enable(); err != nil {
		return err
	}

	// Получаем TLS конфиг с ACME
	tlsConfig := am.GetTLSConfig()
	if tlsConfig != nil {
		s.tlsConfig = tlsConfig
	}

	// Запускаем HTTP listener для ACME challenge
	if err := am.StartACMEHTTP(); err != nil {
		return err
	}

	log.Printf("ACME configured for domain: %s", s.config.ACMEDomain)
	return nil
}
