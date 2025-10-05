package healthchecker

import (
	"enliter-backend/internal/application/services"
	"enliter-backend/internal/infrastructure/cache/redis"
	"enliter-backend/internal/infrastructure/persistence/postgres"
)

type healthChecker struct {
	postgres *postgres.Postgres
	redis    *redis.Redis
}

func New(postgres *postgres.Postgres, redis *redis.Redis) services.HealthChecker {
	return &healthChecker{
		postgres: postgres,
		redis:    redis,
	}
}

func (healthChecker *healthChecker) CheckPostgres() bool {
	return healthChecker.postgres.IsHealthy()
}

func (healthChecker *healthChecker) CheckRedis() bool {
	return healthChecker.redis.IsHealthy()
}
