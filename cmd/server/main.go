package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/K1la/gogrep/internal/distributed"
)

func main() {
	var (
		id          = flag.String("id", "", "Server ID (required)")
		address     = flag.String("address", "", "Server listen address (required)")
		coordinator = flag.String("coordinator", "localhost:8080", "Coordinator address")
	)
	flag.Parse()

	if *id == "" {
		log.Fatal("Server ID is required (-id)")
	}
	if *address == "" {
		log.Fatal("Server address is required (-address)")
	}

	// Создаем сервер
	server := distributed.NewServer(*id, *address, *coordinator)

	// Настраиваем graceful shutdown
	_, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Обработка сигналов для graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Printf("Shutting down server %s...", *id)
		cancel()
	}()

	// Запускаем сервер
	log.Printf("Starting server %s on %s", *id, *address)
	log.Printf("Coordinator: %s", *coordinator)
	
	if err := server.Start(); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
