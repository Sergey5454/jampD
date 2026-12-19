package main

import (
	"log"

	"github.com/jamp/jampD/internal/ui/client"
)

func main() {
	log.Println("=== JampD Client v0.1 ===")

	// Создаем UI
	ui := client.NewAppUI()

	// Строим главное окно
	ui.BuildUI()

	// Показываем окно
	log.Println("Starting UI...")
	ui.Window().ShowAndRun()

	log.Println("Client closed")
}
