package fingerprint

import (
	"time"
)

// TimezoneManager управляет подменой timezone в заголовках
// Это header-level подмена, НЕ реестр (вариант B не существует в v0.1)
type TimezoneManager struct {
	currentTZ string // "" = системный, "auto" = серверный, иначе IANA TZ
}

// NewTimezoneManager создает менеджер timezone
func NewTimezoneManager() *TimezoneManager {
	return &TimezoneManager{
		currentTZ: "", // системный по умолчанию
	}
}

// SetTimezone устанавливает timezone (IANA формат)
func (tm *TimezoneManager) SetTimezone(tz string) {
	tm.currentTZ = tz
}

// GetTimezone возвращает текущий timezone
func (tm *TimezoneManager) GetTimezone() string {
	return tm.currentTZ
}

// GetLocation возвращает time.Location для timezone
func (tm *TimezoneManager) GetLocation() *time.Location {
	if tm.currentTZ == "" {
		return time.Local // системный
	}
	loc, err := time.LoadLocation(tm.currentTZ)
	if err != nil {
		return time.Local // fallback на системный при ошибке
	}
	return loc
}

// HeaderValue возвращает timezone для HTTP заголовков
func (tm *TimezoneManager) HeaderValue() string {
	if tm.currentTZ == "" || tm.currentTZ == "auto" {
		return time.Now().Location().String()
	}
	return tm.currentTZ
}
