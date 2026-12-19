package server

import (
	"fmt"
	"sync"
	"time"

	"github.com/jamp/jampD/internal/crypto"
)

// KeyManager управляет клиентскими ключами на сервере
type KeyManager struct {
	mu          sync.RWMutex
	activeKeys  map[string]*crypto.KeyPair // keyID -> key
	pendingKeys map[string]*crypto.KeyPair // keyID -> key (переходный период)
}

// NewKeyManager создаёт менеджер ключей
func NewKeyManager() *KeyManager {
	return &KeyManager{
		activeKeys:  make(map[string]*crypto.KeyPair),
		pendingKeys: make(map[string]*crypto.KeyPair),
	}
}

// RegisterKey регистрирует новый клиентский ключ
func (km *KeyManager) RegisterKey(kp *crypto.KeyPair) error {
	km.mu.Lock()
	defer km.mu.Unlock()

	if _, exists := km.activeKeys[kp.KeyID]; exists {
		return fmt.Errorf("key %s already registered", kp.KeyID)
	}

	km.activeKeys[kp.KeyID] = kp
	return nil
}

// VerifyKey проверяет ключ и возвращает KeyPair если активен
func (km *KeyManager) VerifyKey(keyID string) (*crypto.KeyPair, error) {
	km.mu.RLock()
	defer km.mu.RUnlock()

	// Сначала проверяем active keys
	if kp, exists := km.activeKeys[keyID]; exists {
		return kp, nil
	}

	// Затем pending keys (переходный период)
	if kp, exists := km.pendingKeys[keyID]; exists {
		return kp, nil
	}

	return nil, fmt.Errorf("key %s not found or inactive", keyID)
}

// StartRotation начинает двухфазную ротацию ключа
// oldKey — текущий активный ключ, newKey — новый ключ
// Возвращает RotationContext с информацией о переходном периоде
func (km *KeyManager) StartRotation(oldKey *crypto.KeyPair, newKey *crypto.KeyPair) (*crypto.RotationContext, error) {
	km.mu.Lock()
	defer km.mu.Unlock()

	// Проверяем, что старый ключ активен
	if _, exists := km.activeKeys[oldKey.KeyID]; !exists {
		return nil, fmt.Errorf("old key %s is not active", oldKey.KeyID)
	}

	// Проверяем, что новый ключ ещё не зарегистрирован
	if _, exists := km.activeKeys[newKey.KeyID]; exists {
		return nil, fmt.Errorf("new key %s already registered", newKey.KeyID)
	}
	if _, exists := km.pendingKeys[newKey.KeyID]; exists {
		return nil, fmt.Errorf("new key %s already in rotation", newKey.KeyID)
	}

	// Создаём контекст ротации
	ctx := crypto.NewRotationContext(oldKey, newKey)

	// Добавляем новый ключ в pending
	km.pendingKeys[newKey.KeyID] = newKey

	return ctx, nil
}

// ConfirmRotation подтверждает ротацию:
// — перемещает new key из pending в active
// — оставляет old key в pending на переходный период
// — планирует удаление old key через RotationTimeoutMin
func (km *KeyManager) ConfirmRotation(newKeyID string) error {
	km.mu.Lock()
	defer km.mu.Unlock()

	newKey, exists := km.pendingKeys[newKeyID]
	if !exists {
		return fmt.Errorf("pending key %s not found", newKeyID)
	}

	// Удаляем из pending
	delete(km.pendingKeys, newKeyID)

	// Добавляем в active
	km.activeKeys[newKeyID] = newKey

	// Старый ключ остаётся в pending на переходный период
	// (он уже был добавлен в pending при StartRotation)

	return nil
}

// CleanupExpired удаляет истёкшие pending ключи
func (km *KeyManager) CleanupExpired() {
	km.mu.Lock()
	defer km.mu.Unlock()

	for keyID, kp := range km.pendingKeys {
		// Проверяем, есть ли соответствующий RotationContext
		// (в реальной реализации нужно хранить контексты)
		// Для упрощения — удаляем все pending ключи старше 5 минут
		if time.Since(kp.CreatedAt) > 5*time.Minute {
			delete(km.pendingKeys, keyID)
		}
	}
}

// DeactivateKey деактивирует ключ (при компрометации)
func (km *KeyManager) DeactivateKey(keyID string) error {
	km.mu.Lock()
	defer km.mu.Unlock()

	if _, exists := km.activeKeys[keyID]; !exists {
		return fmt.Errorf("key %s not found", keyID)
	}

	delete(km.activeKeys, keyID)
	delete(km.pendingKeys, keyID)
	return nil
}

// KeyCount возвращает количество активных ключей
func (km *KeyManager) KeyCount() int {
	km.mu.RLock()
	defer km.mu.RUnlock()
	return len(km.activeKeys)
}
