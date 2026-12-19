package crypto

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"time"
)

// KeyPair представляет пару Ed25519 ключей
type KeyPair struct {
	PrivateKey ed25519.PrivateKey
	PublicKey  ed25519.PublicKey
	KeyID      string // уникальный идентификатор ключа (base64(pubkey)[:16])
	CreatedAt  time.Time
}

// NewKeyPair генерирует новую пару Ed25519 ключей
func NewKeyPair() (*KeyPair, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate ed25519 key: %w", err)
	}

	kp := &KeyPair{
		PrivateKey: priv,
		PublicKey:  pub,
		CreatedAt:  time.Now(),
	}
	kp.KeyID = base64.URLEncoding.EncodeToString(pub)[:16]
	return kp, nil
}

// LoadKeyPair загружает пару ключей из байтов
func LoadKeyPair(priv []byte) (*KeyPair, error) {
	if len(priv) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("invalid private key size: %d", len(priv))
	}
	privKey := ed25519.PrivateKey(priv)
	pub := privKey.Public().(ed25519.PublicKey)

	kp := &KeyPair{
		PrivateKey: privKey,
		PublicKey:  pub,
		CreatedAt:  time.Now(),
	}
	kp.KeyID = base64.URLEncoding.EncodeToString(pub)[:16]
	return kp, nil
}

// PublicKeyHex возвращает публичный ключ в hex
func (kp *KeyPair) PublicKeyHex() string {
	return fmt.Sprintf("%x", kp.PublicKey)
}

// PublicKeyBase64 возвращает публичный ключ в base64
func (kp *KeyPair) PublicKeyBase64() string {
	return base64.URLEncoding.EncodeToString(kp.PublicKey)
}

// KeyRotationState отслеживает состояние двухфазной ротации
type KeyRotationState int

const (
	RotationNone KeyRotationState = iota
	RotationPending   // новый ключ в памяти, не подтверждён
	RotationActive    // новый ключ активен, старый в переходном периоде
	RotationComplete  // старый ключ удалён
)

// RotationContext хранит контекст текущей ротации
type RotationContext struct {
	State       KeyRotationState
	OldKey      *KeyPair // старый ключ (действует в переходный период)
	NewKey      *KeyPair // новый ключ (временно хранится в .tmp)
	StartedAt   time.Time
	ExpiresAt   time.Time // когда старый ключ перестаёт действовать
}

// RotationTimeoutMin — переходный период ротации ключа (минуты)
const RotationTimeoutMin = 5

// NewRotationContext создаёт новый контекст ротации
func NewRotationContext(oldKey, newKey *KeyPair) *RotationContext {
	return &RotationContext{
		State:     RotationPending,
		OldKey:    oldKey,
		NewKey:    newKey,
		StartedAt: time.Now(),
		ExpiresAt: time.Now().Add(RotationTimeoutMin * time.Minute),
	}
}

// IsExpired возвращает true, если переходный период истёк
func (rc *RotationContext) IsExpired() bool {
	return time.Now().After(rc.ExpiresAt)
}

// CanVerifyWithOldKey возвращает true, если старый ключ ещё действителен
func (rc *RotationContext) CanVerifyWithOldKey() bool {
	return rc.State == RotationPending || rc.State == RotationActive
}
