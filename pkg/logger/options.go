package logger

// Option configures a Log instance during initialization.
type Option func(log *Log)

// SetLevel overrides the default minimum logging level (e.g., "debug", "info", "warn", "error").
func SetLevel(level string) Option {
	return func(l *Log) {
		l.Level = level
	}
}

// SetOutput configures log destinations (such as "stdout", "stderr", or file paths)
// to support simultaneous console and file logging.
func SetOutput(output ...string) Option {
	return func(l *Log) {
		l.Output = output
	}
}
