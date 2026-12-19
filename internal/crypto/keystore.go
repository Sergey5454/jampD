package crypto

import (
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

const (
	// KeystoreDir — каталог для хранилища ключей
	KeystoreDir = ".config/jampd"
	// KeystoreFile — имя файла ключа
	KeystoreFile = "client.key"
	// KeystoreTmpFile — временный файл для двухфазной ротации
	KeystoreTmpFile = "client.key.tmp"
)

// Keystore управляет хранением и загрузкой Ed25519 ключей
type Keystore struct {
	Dir  string
	Path string
	Tmp  string
}

// NewKeystore создаёт keystore с кроссплатформенным путём
func NewKeystore() (*Keystore, error) {
	var dir string
	switch runtime.GOOS {
	case "windows":
		dir = filepath.Join(os.Getenv("APPDATA"), "JampD")
	case "darwin":
		dir = filepath.Join(os.Getenv("HOME"), "Library", "Application Support", "JampD")
	default:
		dir = filepath.Join(os.Getenv("HOME"), ".config", "jampd")
	}

	return &Keystore{
		Dir:  dir,
		Path: filepath.Join(dir, KeystoreFile),
		Tmp:  filepath.Join(dir, KeystoreTmpFile),
	}, nil
}

// Save сохраняет приватный ключ в файл 0600
func (ks *Keystore) Save(privKey ed25519.PrivateKey) error {
	if err := os.MkdirAll(ks.Dir, 0700); err != nil {
		return fmt.Errorf("create keystore dir: %w", err)
	}

	data := base64.StdEncoding.EncodeToString(privKey)
	if err := os.WriteFile(ks.Path, []byte(data), 0600); err != nil {
		return fmt.Errorf("write key file: %w", err)
	}
	return nil
}

// SaveTmp сохраняет приватный ключ во временный файл (для двухфазной ротации)
func (ks *Keystore) SaveTmp(privKey ed25519.PrivateKey) error {
	if err := os.MkdirAll(ks.Dir, 0700); err != nil {
		return fmt.Errorf("create keystore dir: %w", err)
	}

	data := base64.StdEncoding.EncodeToString(privKey)
	if err := os.WriteFile(ks.Tmp, []byte(data), 0600); err != nil {
		return fmt.Errorf("write temp key file: %w", err)
	}
	return nil
}

// Load загружает приватный ключ из файла
func (ks *Keystore) Load() (*KeyPair, error) {
	data, err := os.ReadFile(ks.Path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("key file not found: %s", ks.Path)
		}
		return nil, fmt.Errorf("read key file: %w", err)
	}

	privBytes, err := base64.StdEncoding.DecodeString(string(data))
	if err != nil {
		return nil, fmt.Errorf("decode base64 key: %w", err)
	}

	return LoadKeyPair(privBytes)
}

// LoadTmp загружает приватный ключ из временного файла (для двухфазной ротации)
func (ks *Keystore) LoadTmp() (*KeyPair, error) {
	data, err := os.ReadFile(ks.Tmp)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("temp key file not found: %s", ks.Tmp)
		}
		return nil, fmt.Errorf("read temp key file: %w", err)
	}

	privBytes, err := base64.StdEncoding.DecodeString(string(data))
	if err != nil {
		return nil, fmt.Errorf("decode base64 temp key: %w", err)
	}

	return LoadKeyPair(privBytes)
}

// Commit перемещает временный файл в основной (подтверждение ротации)
func (ks *Keystore) Commit() error {
	if _, err := os.Stat(ks.Tmp); os.IsNotExist(err) {
		return fmt.Errorf("temp key file not found, nothing to commit")
	}

	// Удаляем старый ключ
	if err := os.Remove(ks.Path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove old key: %w", err)
	}

	// Перемещаем новый ключ
	if err := os.Rename(ks.Tmp, ks.Path); err != nil {
		return fmt.Errorf("rename temp key to main: %w", err)
	}

	// Убедимся, что права 0600
	if err := os.Chmod(ks.Path, 0600); err != nil {
		return fmt.Errorf("chmod key file: %w", err)
	}

	return nil
}

// Rollback удаляет временный файл (откат ротации)
func (ks *Keystore) Rollback() error {
	if err := os.Remove(ks.Tmp); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove temp key: %w", err)
	}
	return nil
}

// Exists возвращает true, если ключ существует
func (ks *Keystore) Exists() bool {
	_, err := os.Stat(ks.Path)
	return err == nil
}

// HasTmp возвращает true, если есть временный ключ (ротация в процессе)
func (ks *Keystore) HasTmp() bool {
	_, err := os.Stat(ks.Tmp)
	return err == nil
}
