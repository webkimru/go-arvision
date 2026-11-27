// Package logger provides a structured logging abstraction over uber-go/zap,
// decoupling application code from a specific logging library.
package logger

import (
	"go.uber.org/zap"
)

const defaultLogLevel = "info"

// Logger defines the logging contract implemented by zap.SugaredLogger.
type Logger interface {
	Debug(args ...any)
	Debugf(template string, args ...any)
	Debugw(msg string, keysAndValues ...any)
	Info(args ...any)
	Infof(template string, args ...any)
	Infow(msg string, keysAndValues ...any)
	Warn(args ...any)
	Warnf(template string, args ...any)
	Warnw(msg string, keysAndValues ...any)
	Error(args ...any)
	Errorf(template string, args ...any)
	Errorw(msg string, keysAndValues ...any)
	Fatal(args ...any)
	Fatalf(template string, args ...any)
	Fatalw(msg string, keysAndValues ...any)
	Sync() error
}

// Log holds the configured logger instance and initialization settings.
type Log struct {
	Logger
	Level  string
	Output []string
}

// NewZap initializes a Zap logger configured for development (console) or production (JSON) output.
func NewZap(opts ...Option) (*Log, error) {
	l := &Log{
		Level:  defaultLogLevel,
		Output: []string{"stderr"},
	}

	for _, opt := range opts {
		opt(l)
	}

	lvl, err := zap.ParseAtomicLevel(l.Level)
	if err != nil {
		return nil, err
	}

	// Use human-readable console output in debug mode and structured JSON in production.
	var cfg zap.Config
	if lvl.Level() == zap.DebugLevel {
		cfg = zap.NewDevelopmentConfig()
	} else {
		cfg = zap.NewProductionConfig()
	}

	cfg.Level = lvl
	cfg.OutputPaths = l.Output

	zl, err := cfg.Build()
	if err != nil {
		return nil, err
	}

	l.Logger = zl.Sugar()
	return l, nil
}
