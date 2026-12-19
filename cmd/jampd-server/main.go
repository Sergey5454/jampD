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
	configPath := flag.String("config", "/etc/jampd/server.json", "Path to server configuration file")
	flag.Parse()

	log.Println("JampD Server v0.1 starting...")
	log.Printf("Config: %s", *configPath)

	// Создание сервера
	srv := server.NewServer(":443")

	// Запуск сервера
	log.Println("Server listening on :443")
	log.Println("Press Ctrl+C to stop")

	// Ожидание сигналов
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down...")
	os.Exit(0)
}
