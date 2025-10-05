package config

import (
	"enliter-backend/internal/pkg/enum"
	"time"
)

type Common struct {
	TZ          string           `env:"APP_TZ"          env-default:"UTC"`
	Name        string           `env:"APP_NAME"        env-default:"Enliter Backend"`
	Description string           `env:"APP_DESCRIPTION" env-default:"Enliter Backend Description"`
	Environment enum.Environment `env:"APP_ENV"         env-default:"development"                 validate:"oneof=development staging production"`
}

func (cfg *Common) IsDevelopment() bool {
	return cfg.Environment == enum.EnvDevelopment
}

func (cfg *Common) IsStaging() bool {
	return cfg.Environment == enum.EnvStaging
}

func (cfg *Common) IsProduction() bool {
	return cfg.Environment == enum.EnvProduction
}

type Logger struct {
	Debug  bool   `env:"LOGGER_DEBUG"  env-default:"true"`
	Format string `env:"LOGGER_FORMAT" env-default:"console" validate:"oneof=json console"`
}

type Server struct {
	Host string `env:"SERVER_HOST" env-default:"localhost"`
	Port int    `env:"SERVER_PORT" env-default:"8080"`
}

type Postgres struct {
	Host     string `env:"POSTGRES_HOST"     env-default:"localhost"`
	Port     int    `env:"POSTGRES_PORT"     env-default:"5432"`
	User     string `env:"POSTGRES_USER"     env-default:"postgres"`
	Password string `env:"POSTGRES_PASSWORD" env-default:"postgres"`
	Database string `env:"POSTGRES_DATABASE" env-default:"enliter"`
	Timezone string `env:"POSTGRES_TIMEZONE" env-default:"UTC"`

	MaxOpenConns    int           `env:"POSTGRES_MAX_OPEN_CONNS"     env-default:"0"`
	MaxIdleConns    int           `env:"POSTGRES_MAX_IDLE_CONNS"     env-default:"5"`
	ConnMaxLifeTime time.Duration `env:"POSTGRES_CONN_MAX_LIFETIME"  env-default:"1h"`
	ConnMaxIdleTime time.Duration `env:"POSTGRES_CONN_MAX_IDLE_TIME" env-default:"30m"`

	LogLevel      string        `env:"POSTGRES_LOG_LEVEL"      env-default:"info"  validate:"oneof=info warn error silent"`
	SlowThreshold time.Duration `env:"POSTGRES_SLOW_THRESHOLD" env-default:"200ms"`
}

type Redis struct {
	Host     string `env:"REDIS_HOST"     env-default:"localhost"`
	Port     int    `env:"REDIS_PORT"     env-default:"6379"`
	Password string `env:"REDIS_PASSWORD" env-default:""`
	Database int    `env:"REDIS_DATABASE" env-default:"0"`
}

type JWT struct {
	Issuer             string        `env:"JWT_ISSUER"               env-default:"http://dev.enliter.com"`
	AccessTokenSecret  string        `env:"JWT_ACCESS_TOKEN_SECRET"  env-default:"secret"`
	RefreshTokenSecret string        `env:"JWT_REFRESH_TOKEN_SECRET" env-default:"secret"`
	AccessTokenTTL     time.Duration `env:"JWT_ACCESS_TOKEN_TTL"     env-default:"15m"`
	RefreshTokenTTL    time.Duration `env:"JWT_REFRESH_TOKEN_TTL"    env-default:"168h"`
}

type SMTP struct {
	Host     string `env:"SMTP_HOST"      env-default:"localhost"`
	Port     int    `env:"SMTP_PORT"      env-default:"25"`
	Username string `env:"SMTP_USERNAME"  env-default:""`
	Password string `env:"SMTP_PASSWORD"  env-default:""`
	MailFrom string `env:"SMTP_MAIL_FROM" env-default:"<no-reply@example.com>"`
}
