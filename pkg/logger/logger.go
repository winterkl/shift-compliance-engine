package logger

import (
	"context"
	"log/slog"
	"os"
)

// Env represents the application environment.
type Env string

const (
	EnvLocal  Env = "local"
	EnvDev    Env = "dev"
	EnvProd   Env = "prod"
	EnvDemoIn Env = "demo-in"
	EnvCCDev  Env = "cc-dev"
	EnvCCProd Env = "cc-prod"
)

// levelFor maps each environment to its slog level.
// local / dev / cc-dev → Debug  (verbose output for developers)
// prod / cc-prod / demo → Info  (production-safe, no sensitive debug data)
func levelFor(env Env) slog.Level {
	switch env {
	case EnvLocal, EnvDev, EnvCCDev:
		return slog.LevelDebug
	case EnvProd, EnvCCProd, EnvDemoIn:
		return slog.LevelInfo
	default:
		return slog.LevelInfo
	}
}

// Logger wraps slog.Logger and satisfies domain.Logger.
type Logger struct {
	logger *slog.Logger
}

type Option func(*Logger)

func WithService(service string) Option {
	return func(l *Logger) {
		l.logger = l.logger.With("service", service)
	}
}

// New creates a Logger configured for the given environment.
func New(env Env, opts ...Option) *Logger {
	handlerOpts := &slog.HandlerOptions{
		Level: levelFor(env),
	}

	l := &Logger{
		logger: slog.New(slog.NewJSONHandler(os.Stdout, handlerOpts)),
	}
	for _, opt := range opts {
		opt(l)
	}

	return l
}

func (l *Logger) Debug(message string, args ...any) {
	l.logger.Debug(message, args...)
}

func (l *Logger) Info(message string, args ...any) {
	l.logger.Info(message, args...)
}

func (l *Logger) Warning(message string, args ...any) {
	l.logger.Warn(message, args...)
}

func (l *Logger) Error(message string, args ...any) {
	l.logger.Error(message, args...)
}

func (l *Logger) Log(ctx context.Context, level int, message string, args ...any) {
	l.logger.Log(ctx, slog.Level(level), message, args...)
}
