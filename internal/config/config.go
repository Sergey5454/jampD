package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Config — единый профиль конфигурации клиента
type Config struct {
	ServerAddr   string        `json:"server_addr"`    // IP/домен сервера
	KeyPath      string        `json:"key_path"`       // путь к ключу (переопределение)
	Fingerprint  string        `json:"fingerprint"`    // имя отпечатка
	Reconnect    bool          `json:"reconnect"`      // автопереподключение
	MaxBackoff   string        `json:"max_backoff"`    // макс. время backoff (duration string)
	MinBackoff   string        `json:"min_backoff"`    // мин. время backoff
	GeoProfile   GeoProfile    `json:"geo_profile"`    // профиль отпечатка
	Diagnostics  Diagnostics   `json:"diagnostics"`    // настройки диагностики
}

// GeoProfile — профиль геолокации
type GeoProfile struct {
	Timezone  string `json:"timezone"`
	Language  string `json:"language"`
	Locale    string `json:"locale"`
	UserAgent string `json:"user_agent"`
}

// Diagnostics — настройки диагностики
type Diagnostics struct {
	LeakTest     bool `json:"leak_test"`     // тест утечек при старте
	LogLevel     string `json:"log_level"`     // уровень логирования
	LogFile      string `json:"log_file"`      // файл логов
}

// DefaultConfig возвращает конфигурацию по умолчанию
func DefaultConfig() *Config {
	return &Config{
		Reconnect: true,
		MinBackoff: "1s",
		MaxBackoff: "60s",
		Diagnostics: Diagnostics{
			LeakTest: true,
			LogLevel: "info",
		},
	}
}

// ConfigManager управляет конфигурацией
type ConfigManager struct {
	path    string
	config  *Config
}

// NewConfigManager создает менеджер конфигурации
func NewConfigManager() (*ConfigManager, error) {
	// Определяем путь к конфигу
	var path string
	switch os.Getenv("GOOS") {
	case "windows":
		path = filepath.Join(os.Getenv("APPDATA"), "JampD", "config.json")
	default:
		path = filepath.Join(os.Getenv("HOME"), ".config", "jampd", "config.json")
	}

	cm := &ConfigManager{
		path: path,
		config: DefaultConfig(),
	}

	// Загружаем конфиг если существует
	if _, err := os.Stat(cm.path); err == nil {
		if err := cm.Load(); err != nil {
			return nil, err
		}
	}

	return cm, nil
}

// Load загружает конфиг из файла
func (cm *ConfigManager) Load() error {
	data, err := os.ReadFile(cm.path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, cm.config)
}

// Save сохраняет конфиг в файл
func (cm *ConfigManager) Save() error {
	dir := filepath.Dir(cm.path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}

	data, err := json.MarshalIndent(cm.config, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(cm.path, data, 0600)
}

// GetConfig возвращает текущую конфигурацию
func (cm *ConfigManager) GetConfig() *Config {
	return cm.config
}

// Update обновляет конфигурацию и сохраняет
func (cm *ConfigManager) Update(fn func(*Config)) error {
	fn(cm.config)
	return cm.Save()
}
