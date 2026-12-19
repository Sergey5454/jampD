package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/jamp/jampD/internal/app"
	"github.com/jamp/jampD/internal/config"
	"github.com/jamp/jampD/internal/diagnostics"
	"github.com/jamp/jampD/internal/ui"
)

func main() {
	// Загрузка конфигурации
	cfgManager, err := config.NewConfigManager()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	cfg := cfgManager.GetConfig()

	// Инициализация логгера
	logger, err := diagnostics.NewLoggerManager(
		diagnostics.LogInfo,
		cfg.Diagnostics.LogFile,
	)
	if err != nil {
		log.Fatalf("Failed to create logger: %v", err)
	}
	defer logger.Close()

	logger.Info("JampD Client v0.1 starting...")

	// Создание приложения
	appConfig := app.AppConfig{
		ServerAddr: cfg.ServerAddr,
		Reconnect:  cfg.Reconnect,
	}

	clientApp, err := app.NewApp(appConfig)
	if err != nil {
		logger.Fatalf("Failed to create app: %v", err)
	}

	// Запуск приложения
	if err := clientApp.Start(); err != nil {
		logger.Errorf("Failed to start app: %v", err)
		os.Exit(1)
	}

	// Тест утечек при старте
	if cfg.Diagnostics.LeakTest {
		logger.Info("Running leak test...")
		leakTester := diagnostics.NewLeakTester()
		report, err := leakTester.TestAll()
		if err != nil {
			logger.Warnf("Leak test failed: %v", err)
		} else if report.HasLeaks {
			logger.Warn("Leak test detected potential leaks!")
		} else {
			logger.Info("Leak test passed")
		}
	}

	// Запуск трей-иконки
	trayManager := ui.NewTrayManager()
	go func() {
		if err := trayManager.Start(
			func() { logger.Info("Connect clicked") },
			func() { logger.Info("Disconnect clicked") },
			func() {
				logger.Info("Quit clicked")
				clientApp.Stop()
			},
		); err != nil {
			logger.Warnf("Failed to start tray: %v", err)
		}
	}()

	// Ожидание сигналов
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	logger.Info("Shutting down...")
	clientApp.Stop()
	logger.Info("Goodbye!")
}
