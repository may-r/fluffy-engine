package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/user/fluffy-engine/internal/blocklist"
	"github.com/user/fluffy-engine/internal/config"
	"github.com/user/fluffy-engine/internal/metrics"
	"github.com/user/fluffy-engine/internal/server"
)

func main() {
	configPath := flag.String("config", "", "path to config file (default: auto-discover)")
	logLevel := flag.String("log-level", "", "log level: debug, info, warn, error (overrides config)")
	checkDomain := flag.String("check-domain", "", "check if a domain is blocked and exit")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error loading config: %v\n", err)
		os.Exit(1)
	}

	level := cfg.Log.Level
	if *logLevel != "" {
		level = *logLevel
	}
	logger := buildLogger(level, cfg.Log.Format)

	if *checkDomain != "" {
		runCheckDomain(*checkDomain, cfg, logger)
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// watch for SIGHUP to trigger blocklist refresh
	sighupCh := make(chan os.Signal, 1)
	signal.Notify(sighupCh, syscall.SIGHUP)

	stats := metrics.New()
	manager := blocklist.NewManager(cfg, logger)

	logger.Info("loading blocklists...")
	if err := manager.Start(ctx); err != nil {
		logger.Error("failed to load blocklists", "err", err)
		os.Exit(1)
	}

	go func() {
		for {
			select {
			case <-sighupCh:
				logger.Info("SIGHUP received, refreshing blocklists")
				if err := manager.ForceRefresh(ctx); err != nil {
					logger.Warn("forced refresh failed", "err", err)
				}
			case <-ctx.Done():
				return
			}
		}
	}()

	upstream := server.NewUpstream(cfg.Upstreams, 5*time.Second)
	cache := server.NewCache(cfg.Cache.Size, cfg.CacheTTL())
	handler := server.NewHandler(manager, upstream, cache, stats, cfg.BlockMode, logger)
	srv := server.NewServer(cfg, handler, logger)

	if cfg.Metrics.Enabled {
		go func() {
			mux := http.NewServeMux()
			mux.Handle("/metrics", stats.Handler())
			logger.Info("metrics server listening", "addr", cfg.Metrics.Listen)
			if err := http.ListenAndServe(cfg.Metrics.Listen, mux); err != nil {
				logger.Warn("metrics server error", "err", err)
			}
		}()
	}

	s := manager.Stats()
	logger.Info("fluffy-engine ready",
		"listen", cfg.Listen,
		"block_mode", cfg.BlockMode,
		"total_domains", s.TotalDomains,
		"upstreams", cfg.Upstreams,
	)

	if err := srv.ListenAndServe(ctx); err != nil {
		logger.Error("server error", "err", err)
		os.Exit(1)
	}

	logger.Info("fluffy-engine stopped")
}

func runCheckDomain(domain string, cfg *config.Config, logger *slog.Logger) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	manager := blocklist.NewManager(cfg, logger)
	if err := manager.Start(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "failed to load blocklists: %v\n", err)
		os.Exit(1)
	}

	if manager.IsBlocked(domain) {
		fmt.Printf("BLOCKED: %s\n", domain)
		os.Exit(0)
	} else {
		fmt.Printf("NOT BLOCKED: %s\n", domain)
		os.Exit(0)
	}
}

func buildLogger(level, format string) *slog.Logger {
	var lvl slog.Level
	switch level {
	case "debug":
		lvl = slog.LevelDebug
	case "warn":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}

	opts := &slog.HandlerOptions{Level: lvl}
	if format == "json" {
		return slog.New(slog.NewJSONHandler(os.Stdout, opts))
	}
	return slog.New(slog.NewTextHandler(os.Stdout, opts))
}
