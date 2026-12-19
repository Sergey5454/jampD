package fingerprint

import (
	"sync"
)

// Profile описывает профиль отпечатка (TZ, locale, UA)
// "" = системный, "auto" = серверный
type Profile struct {
	Timezone  string `json:"timezone"`  // IANA timezone, "" = системный, "auto" = серверный
	Language  string `json:"language"`  // e.g., "ru-RU", "" = системный
	Locale    string `json:"locale"`    // e.g., "ru_RU.UTF-8"
	UserAgent string `json:"user_agent"` // UA string
}

// NewDefaultProfile возвращает профиль по умолчанию (системные значения)
func NewDefaultProfile() *Profile {
	return &Profile{
		Timezone:  "",
		Language:  "",
		Locale:    "",
		UserAgent: "",
	}
}

// IsEmpty возвращает true, если профиль не установлен (все системные)
func (p *Profile) IsEmpty() bool {
	return p.Timezone == "" && p.Language == "" && p.Locale == "" && p.UserAgent == ""
}

// IsAuto возвращает true, если профиль "auto" (серверный)
func (p *Profile) IsAuto() bool {
	return p.Timezone == "auto"
}

// ProfileManager управляет профилем отпечатка
type ProfileManager struct {
	mu      sync.RWMutex
	profile *Profile
}

// NewProfileManager создает менеджер профилей
func NewProfileManager() *ProfileManager {
	return &ProfileManager{
		profile: NewDefaultProfile(),
	}
}

// GetProfile возвращает текущий профиль
func (pm *ProfileManager) GetProfile() *Profile {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	return pm.profile
}

// SetProfile устанавливает профиль
func (pm *ProfileManager) SetProfile(p Profile) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	pm.profile = &p
}

// ResetToDefault сбрасывает профиль к системным значениям
func (pm *ProfileManager) ResetToDefault() {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	pm.profile = NewDefaultProfile()
}

// ApplyToHeaders применяет профиль к HTTP заголовкам
func (pm *ProfileManager) ApplyToHeaders(headers map[string]string) {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	if pm.profile.Timezone != "" && pm.profile.Timezone != "auto" {
		headers["Timezone"] = pm.profile.Timezone
	}
	if pm.profile.Language != "" {
		headers["Accept-Language"] = pm.profile.Language
	}
	if pm.profile.UserAgent != "" {
		headers["User-Agent"] = pm.profile.UserAgent
	}
}
