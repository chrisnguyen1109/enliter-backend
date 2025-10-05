package services

type HealthChecker interface {
	CheckPostgres() bool
	CheckRedis() bool
}
