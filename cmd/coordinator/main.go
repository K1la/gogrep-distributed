package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/K1la/gogrep/internal/distributed"
)

func main() {
	var (
		address = flag.String("address", "localhost:8080", "Coordinator listen address")
		timeout = flag.Duration("timeout", 30*time.Second, "Request timeout")
	)
	flag.Parse()

	// Создаем конфигурацию координатора
	config := distributed.CoordinatorConfig{
		ListenAddress: *address,
		Quorum: distributed.QuorumConfig{
			TotalServers: 3, // По умолчанию ожидаем 3 сервера
			Required:     2, // Требуем 2 сервера для кворума
		},
		Timeout: *timeout,
	}

	// Создаем координатор
	coordinator := distributed.NewCoordinator(config)

	// Настраиваем graceful shutdown
	_, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Обработка сигналов для graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println("Shutting down coordinator...")
		cancel()
	}()

	// Запускаем координатор
	log.Printf("Starting coordinator on %s", *address)
	log.Printf("Quorum configuration: %d/%d servers required", config.Quorum.Required, config.Quorum.TotalServers)
	
	if err := coordinator.Start(); err != nil {
		log.Fatalf("Failed to start coordinator: %v", err)
	}
}
