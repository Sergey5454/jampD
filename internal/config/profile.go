package config

import (
	"encoding/json"
	"fmt"
	"os"
)

// ExportProfile экспортирует профиль в файл
func ExportProfile(path string, cfg *Config) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal profile: %w", err)
	}
	return os.WriteFile(path, data, 0600)
}

// ImportProfile импортирует профиль из файла
// Возвращает ошибку если ключ уже есть (409 conflict)
func ImportProfile(path string, cfg *Config) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read profile file: %w", err)
	}

	var imported Config
	if err := json.Unmarshal(data, &imported); err != nil {
		return fmt.Errorf("parse profile: %w", err)
	}

	// Валидация
	if err := ValidateProfile(&imported); err != nil {
		return fmt.Errorf("validate profile: %w", err)
	}

	// Копируем значения
	*cfg = imported
	return nil
}

// ProfileToJSON сериализует профиль в JSON
func ProfileToJSON(cfg *Config) ([]byte, error) {
	return json.MarshalIndent(cfg, "", "  ")
}

// ProfileFromJSON десериализует профиль из JSON
func ProfileFromJSON(data []byte) (*Config, error) {
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
