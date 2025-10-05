package postgres

import (
	"context"
	"enliter-backend/internal/infrastructure/config"
	"enliter-backend/internal/pkg/enum"
	"enliter-backend/internal/pkg/logger"
	"fmt"
	"time"

	"gorm.io/gorm"

	pgdriver "gorm.io/driver/postgres"
	gormlogger "gorm.io/gorm/logger"
)

type Postgres struct {
	DB     *gorm.DB
	config *config.Postgres
	logger logger.Logger
}

type gormLogWriter struct {
	logger logger.Logger
}

func (glw *gormLogWriter) Printf(format string, args ...any) {
	glw.logger.Info(fmt.Sprintf(format, args...))
}

func New(config *config.Postgres, logger logger.Logger) *Postgres {
	return &Postgres{
		config: config,
		logger: logger.With("component", "postgres"),
	}
}

func (pg *Postgres) Initialize() error {
	var err error

	dsn := pg.buildDSN(
		pg.config.Host,
		pg.config.Port,
		pg.config.User,
		pg.config.Password,
		pg.config.Database,
		pg.config.Timezone,
	)

	if pg.DB, err = gorm.Open(pgdriver.Open(dsn), &gorm.Config{
		Logger: pg.configureLogger(),
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
		PrepareStmt: true,
	}); err != nil {
		return err
	}

	if err := pg.configureConnectionPool(); err != nil {
		return err
	}

	if err := pg.Ping(); err != nil {
		return err
	}

	pg.logger.InfoKV("Postgres connection initialized",
		"host", pg.config.Host,
		"port", pg.config.Port,
		"user", pg.config.User,
		"database", pg.config.Database,
	)

	return nil
}

func (pg *Postgres) configureLogger() gormlogger.Interface {
	var logLevel gormlogger.LogLevel

	switch pg.config.LogLevel {
	case enum.GormLogSilent.String():
		logLevel = gormlogger.Silent
	case enum.GormLogError.String():
		logLevel = gormlogger.Error
	case enum.GormLogWarn.String():
		logLevel = gormlogger.Warn
	case enum.GormLogInfo.String():
		logLevel = gormlogger.Info
	default:
		logLevel = gormlogger.Info
	}

	return gormlogger.New(
		&gormLogWriter{logger: pg.logger},
		gormlogger.Config{
			SlowThreshold:             pg.config.SlowThreshold,
			LogLevel:                  logLevel,
			IgnoreRecordNotFoundError: true,
			Colorful:                  false,
			ParameterizedQueries:      false,
		},
	)
}

func (pg *Postgres) configureConnectionPool() error {
	sqlDB, err := pg.DB.DB()
	if err != nil {
		return err
	}

	sqlDB.SetMaxIdleConns(pg.config.MaxIdleConns)
	sqlDB.SetMaxOpenConns(pg.config.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(pg.config.ConnMaxLifeTime)
	sqlDB.SetConnMaxIdleTime(pg.config.ConnMaxIdleTime)

	pg.logger.InfoKV("Connection pool configured",
		"max_open_conns", pg.config.MaxOpenConns,
		"max_idle_conns", pg.config.MaxIdleConns,
		"conn_max_lifetime", pg.config.ConnMaxLifeTime.String(),
		"conn_max_idle_time", pg.config.ConnMaxIdleTime.String(),
	)

	return nil
}

func (pg *Postgres) buildDSN(host string, port int, user, password, dbname, timezone string) string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s TimeZone=%s",
		host, port, user, password, dbname, timezone)
}

func (pg *Postgres) Close() error {
	sqlDB, err := pg.DB.DB()
	if err != nil {
		return err
	}

	pg.logger.Info("Closing postgres connection...")

	return sqlDB.Close()
}

func (pg *Postgres) Ping() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	sqlDB, err := pg.DB.DB()
	if err != nil {
		return err
	}

	return sqlDB.PingContext(ctx)
}

func (pg *Postgres) IsHealthy() bool {
	return pg.Ping() == nil
}

func (pg *Postgres) GetDB() *gorm.DB {
	return pg.DB
}

func (pg *Postgres) WithContext(ctx context.Context) *gorm.DB {
	return pg.DB.WithContext(ctx)
}
