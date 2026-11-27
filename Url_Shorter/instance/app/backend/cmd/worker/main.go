package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"shortlink/internal/analytics"
	"shortlink/internal/config"
	"shortlink/internal/database"
	"shortlink/internal/httpapi"
	"shortlink/internal/worker"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("worker stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	db, err := database.Open(cfg, logger)
	if err != nil {
		return err
	}
	if err := httpapi.Migrate(db); err != nil {
		return err
	}

	rootCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	consumer := worker.NewConsumer(
		cfg.KafkaBrokers,
		cfg.KafkaClickTopic,
		cfg.KafkaDLQTopic,
		"shortlink-analytics",
		analytics.NewProcessor(db),
		logger,
	)
	defer consumer.Close()

	healthMux := http.NewServeMux()
	healthMux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	healthMux.HandleFunc("/readyz", func(w http.ResponseWriter, _ *http.Request) {
		if !consumer.Ready() {
			http.Error(w, "not ready", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ready"))
	})
	healthServer := &http.Server{
		Addr:              cfg.WorkerHealthAddr,
		Handler:           healthMux,
		ReadHeaderTimeout: 3 * time.Second,
	}
	go func() {
		if err := healthServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("worker health server", "error", err)
		}
	}()

	errCh := make(chan error, 1)
	go func() {
		errCh <- consumer.Run(rootCtx)
	}()

	select {
	case <-rootCtx.Done():
	case err := <-errCh:
		if err != nil {
			return err
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return healthServer.Shutdown(shutdownCtx)
}
