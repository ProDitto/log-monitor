package main

import (
	"log"
	"log-monitoring/pkg/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	log.Printf("Configuration loaded successfully. Server starting on port %s", cfg.ServerPort)
	// In future steps, we will initialize and start the server here.
}

