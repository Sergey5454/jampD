package fingerprint

import (
	"sync"
)

// HeaderManager управляет браузерными заголовками
type HeaderManager struct {
	mu        sync.RWMutex
	userAgent string
	acceptLang string
	secCHUA   string
	secFetch  map[string]string
}

// NewHeaderManager создает менеджер заголовков
func NewHeaderManager() *HeaderManager {
	return &HeaderManager{
		secFetch: make(map[string]string),
	}
}

// SetUserAgent устанавливает User-Agent
func (hm *HeaderManager) SetUserAgent(ua string) {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	hm.userAgent = ua
}

// GetUserAgent возвращает User-Agent
func (hm *HeaderManager) GetUserAgent() string {
	hm.mu.RLock()
	defer hm.mu.RUnlock()
	if hm.userAgent == "" {
		return "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/120.0.0.0"
	}
	return hm.userAgent
}

// SetAcceptLanguage устанавливает Accept-Language
func (hm *HeaderManager) SetAcceptLanguage(lang string) {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	hm.acceptLang = lang
}

// GetAcceptLanguage возвращает Accept-Language
func (hm *HeaderManager) GetAcceptLanguage() string {
	hm.mu.RLock()
	defer hm.mu.RUnlock()
	if hm.acceptLang == "" {
		return "en-US,en;q=0.9"
	}
	return hm.acceptLang
}

// SetSecCHUA устанавливает Sec-CH-UA
func (hm *HeaderManager) SetSecCHUA(val string) {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	hm.secCHUA = val
}

// GetSecCHUA возвращает Sec-CH-UA
func (hm *HeaderManager) GetSecCHUA() string {
	hm.mu.RLock()
	defer hm.mu.RUnlock()
	return hm.secCHUA
}

// SetSecFetch устанавливает Sec-Fetch-* заголовок
func (hm *HeaderManager) SetSecFetch(key, val string) {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	hm.secFetch[key] = val
}

// GetSecFetch возвращает Sec-Fetch-* заголовок
func (hm *HeaderManager) GetSecFetch(key string) string {
	hm.mu.RLock()
	defer hm.mu.RUnlock()
	return hm.secFetch[key]
}

// BuildHeaders собирает все заголовки в map
func (hm *HeaderManager) BuildHeaders() map[string]string {
	hm.mu.RLock()
	defer hm.mu.RUnlock()

	headers := map[string]string{
		"User-Agent":      hm.userAgent,
		"Accept-Language": hm.acceptLang,
	}

	if hm.secCHUA != "" {
		headers["Sec-CH-UA"] = hm.secCHUA
	}

	for k, v := range hm.secFetch {
		headers[k] = v
	}

	return headers
}
