package logger

import (
	"enliter-backend/internal/infrastructure/config"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type Logger interface {
	Info(msg string, fields ...any)
	Error(msg string, fields ...any)
	Warn(msg string, fields ...any)
	Debug(msg string, fields ...any)
	Fatal(msg string, fields ...any)

	InfoKV(msg string, keysAndValues ...any)
	ErrorKV(msg string, keysAndValues ...any)
	WarnKV(msg string, keysAndValues ...any)
	DebugKV(msg string, keysAndValues ...any)
	FatalKV(msg string, keysAndValues ...any)

	With(keysAndValues ...any) Logger

	Sync() error
}

type zapLogger struct {
	zap   *zap.Logger
	sugar *zap.SugaredLogger
}

func New(config *config.Logger) Logger {
	var (
		zapConfig zap.Config
		logLevel  zapcore.Level
	)

	if config.Debug {
		logLevel = zapcore.DebugLevel
	} else {
		logLevel = zapcore.InfoLevel
	}

	if config.Format == "json" {
		zapConfig = zap.NewProductionConfig()
		zapConfig.Level = zap.NewAtomicLevelAt(logLevel)
		zapConfig.EncoderConfig.TimeKey = "timestamp"
		zapConfig.EncoderConfig.EncodeTime = zapcore.TimeEncoderOfLayout(time.RFC3339)
	} else {
		zapConfig = zap.NewDevelopmentConfig()
		zapConfig.Level = zap.NewAtomicLevelAt(logLevel)
		zapConfig.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
		zapConfig.EncoderConfig.EncodeTime = zapcore.TimeEncoderOfLayout(time.RFC3339)
	}

	logger, err := zapConfig.Build(zap.AddCallerSkip(1))
	if err != nil {
		panic(err)
	}

	return &zapLogger{
		zap:   logger,
		sugar: logger.Sugar(),
	}
}

func (l *zapLogger) Debug(msg string, fields ...any) {
	if len(fields) > 0 {
		l.sugar.Debugf(msg, fields...)
	} else {
		l.sugar.Debug(msg)
	}
}

func (l *zapLogger) Info(msg string, fields ...any) {
	if len(fields) > 0 {
		l.sugar.Infof(msg, fields...)
	} else {
		l.sugar.Info(msg)
	}
}

func (l *zapLogger) Warn(msg string, fields ...any) {
	if len(fields) > 0 {
		l.sugar.Warnf(msg, fields...)
	} else {
		l.sugar.Warn(msg)
	}
}

// Error logs an error message.
func (l *zapLogger) Error(msg string, fields ...any) {
	if len(fields) > 0 {
		l.sugar.Errorf(msg, fields...)
	} else {
		l.sugar.Error(msg)
	}
}

func (l *zapLogger) Fatal(msg string, fields ...any) {
	if len(fields) > 0 {
		l.sugar.Fatalf(msg, fields...)
	} else {
		l.sugar.Fatal(msg)
	}
}

func (l *zapLogger) DebugKV(msg string, keysAndValues ...any) {
	l.sugar.Debugw(msg, keysAndValues...)
}

func (l *zapLogger) InfoKV(msg string, keysAndValues ...any) {
	l.sugar.Infow(msg, keysAndValues...)
}

func (l *zapLogger) WarnKV(msg string, keysAndValues ...any) {
	l.sugar.Warnw(msg, keysAndValues...)
}

func (l *zapLogger) ErrorKV(msg string, keysAndValues ...any) {
	l.sugar.Errorw(msg, keysAndValues...)
}

func (l *zapLogger) FatalKV(msg string, keysAndValues ...any) {
	l.sugar.Fatalw(msg, keysAndValues...)
}

func (l *zapLogger) With(keysAndValues ...any) Logger {
	newSugar := l.sugar.With(keysAndValues...)

	return &zapLogger{
		zap:   newSugar.Desugar(),
		sugar: newSugar,
	}
}

func (l *zapLogger) Sync() error {
	return l.zap.Sync()
}
