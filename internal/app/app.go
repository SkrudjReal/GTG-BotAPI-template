package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/i-execute/GTG-BotAPI-template/internal/bot"
	"github.com/i-execute/GTG-BotAPI-template/internal/broker"
	"github.com/i-execute/GTG-BotAPI-template/internal/cache"
	"github.com/i-execute/GTG-BotAPI-template/internal/config"
	"github.com/i-execute/GTG-BotAPI-template/internal/observability"
	"github.com/i-execute/GTG-BotAPI-template/internal/storage"
	"github.com/i-execute/GTG-BotAPI-template/internal/webapp"
)

// Run wires all infrastructure dependencies (DB, Redis/Memory cache, Kafka/Noop
// broker, Prometheus metrics, Mini App HTTP server, GTG MTProto bot engine) and
// manages graceful shutdown within cfg.ShutdownBudget.
func Run(ctx context.Context, cfg config.Config) error {
	log := newLogger(cfg)

	repo, err := storage.Open(ctx, cfg)
	if err != nil {
		return fmt.Errorf("app: open storage: %w", err)
	}
	defer func() {
		sCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownBudget)
		defer cancel()
		_ = repo.Close(sCtx)
	}()

	var cacheStore cache.Store
	switch cfg.CacheDriver {
	case "redis":
		cacheStore, err = cache.NewRedis(ctx, cfg.RedisAddr, cfg.RedisPass, cfg.RedisDB)
		if err != nil {
			return fmt.Errorf("app: open redis: %w", err)
		}
	default:
		cacheStore = cache.NewMemory(cfg.ThrottleCacheSize)
	}
	defer func() { _ = cacheStore.Close() }()

	var pub broker.Publisher = broker.NoopPublisher{}
	if cfg.BrokerDriver == "kafka" {
		pub, err = broker.NewKafka(cfg.KafkaBrokers, cfg.KafkaTopic, cfg.KafkaClientID)
		if err != nil {
			return fmt.Errorf("app: open kafka: %w", err)
		}
	}
	defer func() { _ = pub.Close() }()

	metrics := observability.NewMetrics("gtg_bot")
	if stats, err := repo.Stats(ctx); err == nil {
		metrics.ActiveChats.Set(float64(stats.ActiveChats))
	}

	httpSrv, err := webapp.NewServer(webapp.Dependencies{
		Addr:       cfg.HTTPAddr,
		BotToken:   cfg.BotToken,
		InitMaxAge: cfg.WebAppInitMaxAge,
		Repo:       repo,
		Cache:      cacheStore,
		Metrics:    metrics,
		Logger:     log,
	})
	if err != nil {
		return fmt.Errorf("app: init webapp server: %w", err)
	}

	httpErrCh := make(chan error, 1)
	go func() {
		log.Info("mini app & metrics http server listening", "addr", cfg.HTTPAddr)
		if err := httpSrv.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			httpErrCh <- err
		}
	}()
	defer func() {
		sCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownBudget)
		defer cancel()
		_ = httpSrv.Shutdown(sCtx)
	}()

	engine := bot.NewEngine(cfg, log, repo, cacheStore, pub, metrics)
	botErrCh := make(chan error, 1)
	go func() {
		botErrCh <- engine.Run(ctx)
	}()

	select {
	case <-ctx.Done():
		log.Info("shutdown signal received, draining", "budget", cfg.ShutdownBudget)
		return nil
	case err := <-httpErrCh:
		return fmt.Errorf("http server: %w", err)
	case err := <-botErrCh:
		return err
	}
}

func newLogger(cfg config.Config) *slog.Logger {
	opts := &slog.HandlerOptions{Level: slog.LevelInfo}
	if cfg.Env == "dev" {
		opts.Level = slog.LevelDebug
	}
	if cfg.LogJSON {
		return slog.New(slog.NewJSONHandler(os.Stdout, opts))
	}
	return slog.New(slog.NewTextHandler(os.Stdout, opts))
}
