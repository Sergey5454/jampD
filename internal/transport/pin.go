package transport

import (
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"fmt"
)

// PinManager управляет PIN самоподписанного сертификата
// PIN — это хеш DER-байтов публичного ключа сертификата.
// Клиент сверяет отпечаток TLS-рукопожатия с профилем.
type PinManager struct {
	expectedPin string // ожидаемый PIN (база данных)
}

// NewPinManager создаёт менеджер PIN
func NewPinManager() *PinManager {
	return &PinManager{}
}

// SetExpectedPin устанавливает ожидаемый PIN сертификата
func (pm *PinManager) SetExpectedPin(pin string) {
	pm.expectedPin = pin
}

// GetExpectedPin возвращает ожидаемый PIN
func (pm *PinManager) GetExpectedPin() string {
	return pm.expectedPin
}

// PinFromCert вычисляет PIN из сертификата (SHA256 DER-байтов)
func PinFromCert(cert *x509.Certificate) string {
	h := sha256.New()
	h.Write(cert.Raw)
	return base64.URLEncoding.EncodeToString(h.Sum(nil))
}

// PinFromPEM вычисляет PIN из PEM-сертификата
func PinFromPEM(der []byte) string {
	h := sha256.New()
	h.Write(der)
	return base64.URLEncoding.EncodeToString(h.Sum(nil))
}

// VerifyPin проверяет PIN сертификата
func (pm *PinManager) VerifyPin(cert *x509.Certificate) error {
	pin := PinFromCert(cert)
	if pm.expectedPin == "" {
		// Если PIN не установлен, просто возвращаем вычисленный
		return nil
	}
	if pin != pm.expectedPin {
		return fmt.Errorf("PIN mismatch: expected %s, got %s", pm.expectedPin, pin)
	}
	return nil
}

// GenerateSelfSignedPin генерирует PIN из самоподписанного сертификата
func GenerateSelfSignedPin(certDER []byte) string {
	return PinFromPEM(certDER)
}
