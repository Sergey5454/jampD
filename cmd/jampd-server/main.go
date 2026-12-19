package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/jamp/jampD/internal/server"
)

func main() {
	configPath := flag.String("config", "server.json", "Path to server configuration file")
	flag.Parse()

	log.Println("=== JampD Server v0.1 ===")
	log.Printf("Config: %s", *configPath)

	// Загрузка конфигурации
	config := server.ServerConfig{
		ConfigPath: *configPath,
		ListenAddr: ":443",
		ServerID:   "jampd-server",
	}

	// Попытка чтения server.json
	if data, err := os.ReadFile(*configPath); err == nil {
		if err := server.UnmarshalConfig(data, &config); err == nil {
			log.Printf("Config loaded from %s", *configPath)
		} else {
			log.Printf("Warning: could not parse config: %v", err)
		}
	}

	// Создание сервера
	srv, err := server.NewServer(config)
	if err != nil {
		log.Fatalf("Failed to create server: %v", err)
	}

	log.Println("Server listening on :443 (TLS)")
	log.Println("Press Ctrl+C to stop")

	// Запуск сервера
	go func() {
		if err := srv.Start(); err != nil {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Ожидание сигналов
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down...")
	srv.Stop()
	log.Println("Goodbye!")
}
