package server

import (
	"encoding/json"
)

// UnmarshalConfig десериализует конфигурацию сервера
func UnmarshalConfig(data []byte, config *ServerConfig) error {
	return json.Unmarshal(data, config)
}

// MarshalConfig сериализует конфигурацию сервера
func MarshalConfig(config *ServerConfig) ([]byte, error) {
	return json.MarshalIndent(config, "", "  ")
}

// DefaultServerConfig возвращает конфигурацию по умолчанию
func DefaultServerConfig() *ServerConfig {
	return &ServerConfig{
		ListenAddr: ":443",
		ServerID:   "jampd-server",
	}
}
