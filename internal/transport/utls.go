package transport

import "fmt"

// FingerprintProfile описывает профиль отпечатка браузера
// TODO: реализовать с github.com/jxskims/utls
type FingerprintProfile struct {
	Name          string   // "chrome-120", "firefox-121", etc.
	ALPNProtocols []string // ["h2", "http/1.1"]
}

// ChromeFingerprints — предопределённые отпечатки Chrome
var ChromeFingerprints = map[string]FingerprintProfile{
	"chrome-120": {
		Name:          "chrome-120",
		ALPNProtocols: []string{"h2", "http/1.1"},
	},
	"chrome-121": {
		Name:          "chrome-121",
		ALPNProtocols: []string{"h2", "http/1.1"},
	},
}

// GetDefaultFingerprint возвращает стандартный отпечаток Chrome
func GetDefaultFingerprint() FingerprintProfile {
	return ChromeFingerprints["chrome-120"]
}

// GetFingerprint возвращает отпечаток по имени
func GetFingerprint(name string) (FingerprintProfile, error) {
	fp, exists := ChromeFingerprints[name]
	if !exists {
		return FingerprintProfile{}, fmt.Errorf("fingerprint %s not found", name)
	}
	return fp, nil
}

// CreateUTLSConfig создаёт uTLS конфигурацию с отпечатком Chrome
// TODO: реализовать с github.com/jxskims/utls
func CreateUTLSConfig(profile FingerprintProfile) error {
	return nil
}

// DialUTLS устанавливает uTLS соединение с отпечатком
// TODO: реализовать с github.com/jxskims/utls
func DialUTLS(addr string, profile FingerprintProfile) error {
	if err := CreateUTLSConfig(profile); err != nil {
		return err
	}
	_ = addr // серверный адрес
	return nil
}
