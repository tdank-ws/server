package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"server/internal/app"
	"server/internal/config"
)

// version is set at build time: go build -ldflags "-X main.version=1.2.3" ./cmd/server
var version = "dev"

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := app.Run(ctx, cfg, version); err != nil {
		log.Fatalf("run server: %v", err)
	}
}
