package fingerprint

import (
	"sync"
)

// LocaleManager управляет языком и локалью
type LocaleManager struct {
	mu       sync.RWMutex
	language string // e.g., "ru-RU"
	locale   string // e.g., "ru_RU.UTF-8"
}

// NewLocaleManager создает менеджер локали
func NewLocaleManager() *LocaleManager {
	return &LocaleManager{
		language: "", // системный по умолчанию
		locale:   "",
	}
}

// SetLocale устанавливает язык и локаль
func (lm *LocaleManager) SetLocale(language, locale string) {
	lm.mu.Lock()
	defer lm.mu.Unlock()
	lm.language = language
	lm.locale = locale
}

// GetLanguage возвращает язык
func (lm *LocaleManager) GetLanguage() string {
	lm.mu.RLock()
	defer lm.mu.RUnlock()
	return lm.language
}

// GetLocale возвращает локаль
func (lm *LocaleManager) GetLocale() string {
	lm.mu.RLock()
	defer lm.mu.RUnlock()
	return lm.locale
}

// HeaderValue возвращает Accept-Language для HTTP заголовков
func (lm *LocaleManager) HeaderValue() string {
	lm.mu.RLock()
	defer lm.mu.RUnlock()
	if lm.language == "" {
		return "en-US,en;q=0.9" // дефолт
	}
	return lm.language + ";q=0.9"
}
