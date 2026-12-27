package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ssenthilnathan3/flaggo/internal/config"
	"github.com/ssenthilnathan3/flaggo/internal/httpapi"
	"github.com/ssenthilnathan3/flaggo/internal/kvgo"
	"github.com/ssenthilnathan3/flaggo/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	storage := kvgo.NewClient(cfg.KVGOEndpoints, &http.Client{Timeout: cfg.RequestTimeout}, cfg.KVGOAuthToken)
	api := httpapi.New(service.New(storage), cfg.AdminToken)
	server := &http.Server{
		Addr:              cfg.Address,
		Handler:           api.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErrors := make(chan error, 1)
	go func() {
		log.Printf("Flaggo listening on http://%s", cfg.Address)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
	select {
	case signal := <-signals:
		log.Printf("Shutting down after %s", signal)
	case err := <-serverErrors:
		log.Fatalf("HTTP server failed: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("Shutdown failed: %v", err)
	}
}
