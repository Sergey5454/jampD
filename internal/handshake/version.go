package handshake

import (
	"fmt"
	"strings"
)

// VersionManager управляет согласованием версии протокола
type VersionManager struct {
	serverVersion string
}

// NewVersionManager создает менеджер версий
func NewVersionManager(serverVersion string) *VersionManager {
	return &VersionManager{
		serverVersion: serverVersion,
	}
}

// Negotiate согласует версию: возвращает min(client, server)
func (vm *VersionManager) Negotiate(clientVersion string) (string, error) {
	clientSemver := parseVersion(clientVersion)
	serverSemver := parseVersion(vm.serverVersion)

	if clientSemver == nil || serverSemver == nil {
		return "", fmt.Errorf("invalid version format")
	}

	// Возвращаем min(client, server)
	min := clientSemver
	if serverSemver.LessThan(clientSemver) {
		min = serverSemver
	}

	// Проверяем совместимость
	if !vm.isCompatible(clientSemver, serverSemver) {
		return "", fmt.Errorf("unsupported_version: client %s not compatible with server %s",
			clientVersion, vm.serverVersion)
	}

	return min.String(), nil
}

// CheckCompatible проверяет совместимость версий
func (vm *VersionManager) CheckCompatible(clientVersion string) error {
	_, err := vm.Negotiate(clientVersion)
	return err
}

// isCompatible проверяет, совместимы ли версии
func (vm *VersionManager) isCompatible(client, server *SemVer) bool {
	// Для v1.x.x — совместимость по мажорной версии
	return client.Major == server.Major
}

// SemVer представляет семантическую версию
type SemVer struct {
	Major uint32
	Minor uint32
	Patch uint32
}

// parseVersion парсит строку версии в SemVer
func parseVersion(v string) *SemVer {
	parts := strings.Split(v, ".")
	if len(parts) < 2 {
		return nil
	}

	var major, minor, patch uint32
	fmt.Sscanf(parts[0], "%d", &major)
	fmt.Sscanf(parts[1], "%d", &minor)
	if len(parts) > 2 {
		fmt.Sscanf(parts[2], "%d", &patch)
	}

	return &SemVer{Major: major, Minor: minor, Patch: patch}
}

// String возвращает строковое представление версии
func (sv *SemVer) String() string {
	return fmt.Sprintf("%d.%d.%d", sv.Major, sv.Minor, sv.Patch)
}

// LessThan возвращает true, если sv < other
func (sv *SemVer) LessThan(other *SemVer) bool {
	if sv.Major != other.Major {
		return sv.Major < other.Major
	}
	if sv.Minor != other.Minor {
		return sv.Minor < other.Minor
	}
	return sv.Patch < other.Patch
}
