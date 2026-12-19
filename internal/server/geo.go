package server

import (
	"fmt"
	"encoding/json"
	"net/http"
	"sync"
)

// GeoProfile — профиль отпечатка (TZ/локаль/UA)
type GeoProfile struct {
	Timezone  string `json:"timezone"`  // IANA timezone (e.g., "Europe/Moscow")
	Language  string `json:"language"`  // e.g., "ru-RU"
	UserAgent string `json:"user_agent"`
	Locale    string `json:"locale"`    // e.g., "ru_RU.UTF-8"
}

// GeoManager управляет профилями отпечатка
type GeoManager struct {
	mu       sync.RWMutex
	profile  GeoProfile
	defaults GeoProfile
}

// NewGeoManager создаёт менеджер с дефолтными значениями
func NewGeoManager() *GeoManager {
	return &GeoManager{
		profile: GeoProfile{
			Timezone:  "", // "" = системный
			Language:  "",
			UserAgent: "",
			Locale:    "",
		},
		defaults: GeoProfile{
			Timezone:  "UTC",
			Language:  "en-US",
			UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/120.0.0.0",
			Locale:    "en_US.UTF-8",
		},
	}
}

// GetProfile возвращает текущий профиль
func (gm *GeoManager) GetProfile() GeoProfile {
	gm.mu.RLock()
	defer gm.mu.RUnlock()
	return gm.profile
}

// SetProfile устанавливает профиль отпечатка
func (gm *GeoManager) SetProfile(p GeoProfile) error {
	gm.mu.Lock()
	defer gm.mu.Unlock()

	// Валидация IANA timezone
	if p.Timezone != "" && !isValidIANATZ(p.Timezone) {
		return fmt.Errorf("invalid IANA timezone: %s", p.Timezone)
	}

	gm.profile = p
	return nil
}

// ResetToDefault сбрасывает профиль к дефолтным значениям
func (gm *GeoManager) ResetToDefault() {
	gm.mu.Lock()
	defer gm.mu.Unlock()
	gm.profile = gm.defaults
}

// isValidIANATZ проверяет, что timezone — валидный IANA идентификатор
func isValidIANATZ(tz string) bool {
	// В реальной реализации — проверка через time.LoadLocation
	// Для v0.1 — заглушка
	return len(tz) > 0
}

// handleGeo обрабатывает запросы профиля отпечатка
func (gm *GeoManager) handleGeo(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(gm.GetProfile())

	case http.MethodPut:
		var profile GeoProfile
		if err := json.NewDecoder(r.Body).Decode(&profile); err != nil {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		if err := gm.SetProfile(profile); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusOK)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
