package app

import (
	"context"
	"log"
	"time"

	"server/internal/config"
	"server/internal/httpx"
)

const shutdownTimeout = 10 * time.Second

// Run serves HTTP until ctx is cancelled, then shuts down gracefully.
func Run(ctx context.Context, cfg config.Config, version string) error {
	srv := httpx.NewServer(cfg.Addr(), httpx.NewRouter(version))

	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe() }()
	log.Printf("starting server on %s (version %s)", srv.Addr, version)

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	log.Print("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
