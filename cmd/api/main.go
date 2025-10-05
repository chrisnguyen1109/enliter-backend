package main

import (
	"context"
	"enliter-backend/internal/infrastructure/cache/redis"
	"enliter-backend/internal/infrastructure/config"
	"enliter-backend/internal/infrastructure/persistence/postgres"
	"enliter-backend/internal/pkg/logger"
	"enliter-backend/internal/presentation/http/server"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// Load configuration
	commonCfg := &config.Common{}
	loggerCfg := &config.Logger{}
	serverCfg := &config.Server{}
	postgresCfg := &config.Postgres{}
	redisCfg := &config.Redis{}
	jwtCfg := &config.JWT{}

	if err := config.Load([]any{
		commonCfg,
		loggerCfg,
		serverCfg,
		postgresCfg,
		redisCfg,
		jwtCfg,
	}, "configs/api.env"); err != nil {
		log.Fatal("Failed to load configuration cause ", err)
	}

	logger := logger.New(loggerCfg)

	defer func() { _ = logger.Sync() }()

	postgres := postgres.New(postgresCfg, logger)
	if err := postgres.Initialize(); err != nil {
		logger.FatalKV("Failed to initialize connection to postgres", "error", err)
	}

	defer func() { _ = postgres.Close() }()

	redis := redis.New(redisCfg, logger)
	if err := redis.Initialize(); err != nil {
		logger.FatalKV("Failed to initialize connection to redis", "error", err)
	}

	defer func() { _ = redis.Close() }()

	server := server.New(commonCfg, serverCfg, jwtCfg, logger, postgres, redis)

	go func() {
		if err := server.Run(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.FatalKV("Failed to start server", "error", err)
		}
	}()

	sigCh := make(chan os.Signal, 1)

	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sigCh)

	sig := <-sigCh
	logger.InfoKV("Shutdown signal received", "signal", sig.String())

	// Give ongoing requests time to complete
	shutdownTimeout := 5 * time.Second

	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		// If context times out or shutdown fails, force close
		logger.FatalKV("Graceful shutdown timed out / failed; forcing close", "error", err)
	}

	logger.Info("Graceful shutdown complete")
}
