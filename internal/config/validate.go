package config

import (
	"fmt"
	"net"
	"net/url"
	"strings"
)

// ValidateProfile валидирует профиль конфигурации
func ValidateProfile(cfg *Config) error {
	// Валидация server_addr
	if cfg.ServerAddr == "" {
		return fmt.Errorf("server_addr is required")
	}

	if err := ValidateServerAddr(cfg.ServerAddr); err != nil {
		return fmt.Errorf("invalid server_addr: %w", err)
	}

	// Валидация IANA timezone
	if cfg.GeoProfile.Timezone != "" && cfg.GeoProfile.Timezone != "auto" {
		if !isValidIANATZ(cfg.GeoProfile.Timezone) {
			return fmt.Errorf("invalid IANA timezone: %s", cfg.GeoProfile.Timezone)
		}
	}

	return nil
}

// ValidateServerAddr валидирует адрес сервера
func ValidateServerAddr(addr string) error {
	// Проверяем, что это валидный URL/hostname/IP
	u, err := url.Parse(addr)
	if err != nil {
		return fmt.Errorf("parse address: %w", err)
	}

	host := u.Hostname()
	if host == "" {
		return fmt.Errorf("empty hostname")
	}

	// Проверяем, что это IP или валидный hostname
	if net.ParseIP(host) == nil {
		// Это hostname — проверяем формат
		if !isValidHostname(host) {
			return fmt.Errorf("invalid hostname: %s", host)
		}
	}

	return nil
}

// ValidateConnection проверяет доступность сервера (ping)
func ValidateConnection(addr string) error {
	// TODO: реальный ping/check
	// Для v0.1 — заглушка
	if addr == "" {
		return fmt.Errorf("empty address")
	}
	return nil
}

// isValidHostname проверяет валидность hostname
func isValidHostname(host string) bool {
	// Hostname может содержать буквы, цифры, дефисы, точки
	for _, r := range host {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') || r == '-' || r == '.') {
			return false
		}
	}
	return len(host) > 0 && len(host) <= 253
}

// isValidIANATZ проверяет валидность IANA timezone
func isValidIANATZ(tz string) bool {
	// В реальной реализации — time.LoadLocation(tz)
	// Для v0.1 — базовая проверка формата
	return strings.Contains(tz, "/") && len(tz) > 3
}
