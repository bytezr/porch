package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"porch/internal/collector"
	"porch/internal/config"
	"porch/internal/metrics"
	"porch/internal/server"
	"porch/web"
)

var version = "0.1.0"

func main() {
	if err := run(); err != nil {
		slog.Error("Porch stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	configPath := flag.String("config", "config.yaml", "Path to YAML configuration")
	listen := flag.String("listen", "", "Override listening address")
	showVersion := flag.Bool("version", false, "Print Porch version")
	flag.Parse()
	if *showVersion {
		fmt.Println("Porch", version)
		return nil
	}
	cfg, err := config.Load(*configPath)
	if err != nil {
		return err
	}
	if *listen != "" {
		cfg.Server.Listen = *listen
		if err := cfg.Validate(); err != nil {
			return err
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	store := metrics.NewStore(int(time.Duration(cfg.Collector.HistoryMinutes) * time.Minute / cfg.Collector.Interval))
	initCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	collect := collector.New(initCtx, cfg, store, version)
	cancel()
	go collect.Run(ctx)
	srv := &http.Server{Addr: cfg.Server.Listen, Handler: server.New(collect.System(), store, web.Assets()), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 << 10}
	result := make(chan error, 1)
	go func() { result <- srv.ListenAndServe() }()
	slog.Info("Porch is ready", "address", cfg.Server.Listen, "host", collect.String(), "version", version)
	select {
	case err := <-result:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return srv.Close()
		}
	}
	return nil
}
