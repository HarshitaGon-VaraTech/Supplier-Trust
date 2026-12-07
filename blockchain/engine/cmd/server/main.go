package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"supplier-trust/engine/internal/api"
	"supplier-trust/engine/internal/config"
	"supplier-trust/engine/internal/docker"
)

func main() {
	if err := run(); err != nil {
		slog.Error("engine stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	if err := loadLocalEnv(); err != nil {
		return err
	}
	cfg, err := config.Load()

	manager, err := docker.New(cfg.DockerHost)
	if err != nil {
		return err
	}
	defer manager.Close()

	if err != nil {
		return err
	}
	server := &http.Server{
		Addr:              fmt.Sprintf("127.0.0.1:%d", cfg.Port),
		Handler:           api.NewRouter(cfg.Token, manager.Ping),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	result := make(chan error, 1)
	go func() { result <- server.ListenAndServe() }()
	slog.Info("engine starting", "address", server.Addr)
	select {
	case err := <-result:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return err
		}
		if err := <-result; !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		slog.Info("engine stopped gracefully")
		return nil
	}
}

func loadLocalEnv() error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	for {
		module, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err == nil && strings.HasPrefix(string(module), "module supplier-trust/engine\n") {
			path := filepath.Join(dir, "..", "..", ".env")
			if err := godotenv.Load(path); err != nil && !errors.Is(err, os.ErrNotExist) {
				return fmt.Errorf("load local .env: %w", err)
			}
			return nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return nil
		}
		dir = parent
	}
}
