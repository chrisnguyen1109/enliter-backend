package redis

import (
	"context"
	"enliter-backend/internal/infrastructure/config"
	"enliter-backend/internal/pkg/logger"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type Redis struct {
	Client redis.UniversalClient
	config *config.Redis
	logger logger.Logger
}

func New(config *config.Redis, logger logger.Logger) *Redis {
	return &Redis{
		config: config,
		logger: logger.With("component", "redis"),
	}
}

func (rd *Redis) Initialize() error {
	rd.Client = redis.NewClient(&redis.Options{
		Addr:     rd.GetAddr(),
		Password: rd.config.Password,
		DB:       rd.config.Database,
	})

	if err := rd.Ping(); err != nil {
		return err
	}

	rd.logger.InfoKV("Redis connection initialized",
		"host", rd.config.Host,
		"port", rd.config.Port,
		"database", rd.config.Database,
	)

	return nil
}

func (rd *Redis) GetAddr() string {
	return fmt.Sprintf("%s:%d", rd.config.Host, rd.config.Port)
}

func (rd *Redis) Ping() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return rd.Client.Ping(ctx).Err()
}

func (rd *Redis) IsHealthy() bool {
	return rd.Ping() == nil
}

func (rd *Redis) Close() error {
	rd.logger.Info("Closing redis connection...")

	return rd.Client.Close()
}

func (rd *Redis) GetClient() redis.UniversalClient {
	return rd.Client
}
