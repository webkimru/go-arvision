// Package sqlite provides a CGo-free SQLite database connection and embedded
// schema migration support via pressly/goose.
package sqlite

import (
	"database/sql"
	"embed"
	"fmt"
	"strings"

	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite"
)

// Logger defines the minimal logging interface required by the goose adapter.
type Logger interface {
	Infof(template string, args ...any)
}

type gooseLogger struct {
	l Logger
}

func (g gooseLogger) Fatalf(format string, v ...any) {
	// goose.Up returns errors directly, so fatal messages are surfaced via return values.
	g.l.Infof(strings.TrimSpace(format), v...)
}

func (g gooseLogger) Printf(format string, v ...any) {
	msg := strings.TrimSpace(fmt.Sprintf(format, v...))
	if strings.Contains(msg, "no migrations to run") {
		return
	}

	g.l.Infof("%s", msg)
}

// SQLite wraps the standard database/sql connection pool.
type SQLite struct {
	DB *sql.DB
}

// New opens a SQLite database with WAL mode, busy timeout, and foreign keys enabled
// to prevent lock errors and enforce referential integrity.
func New(dbPath string) (*SQLite, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)", dbPath)

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("sqlite - New - sql.Open: %w", err)
	}

	// Limit the pool to a single connection so concurrent writes serialize cleanly
	// in Go rather than failing with SQLITE_BUSY (database is locked).
	db.SetMaxOpenConns(1)

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("sqlite - New - db.Ping: %w", err)
	}

	return &SQLite{DB: db}, nil
}

// Migrate applies all pending embedded SQL migrations to the SQLite database.
func (s *SQLite) Migrate(migrationsFS embed.FS, dir string, l Logger) error {
	if l != nil {
		goose.SetLogger(gooseLogger{l: l})
	} else {
		goose.SetLogger(goose.NopLogger())
	}

	goose.SetBaseFS(migrationsFS)

	if err := goose.SetDialect("sqlite3"); err != nil {
		return fmt.Errorf("sqlite - Migrate - goose.SetDialect: %w", err)
	}

	if err := goose.Up(s.DB, dir); err != nil {
		return fmt.Errorf("sqlite - Migrate - goose.Up: %w", err)
	}

	return nil
}

// Close releases the underlying database resources.
func (s *SQLite) Close() error {
	if s.DB == nil {
		return nil
	}

	if err := s.DB.Close(); err != nil {
		return fmt.Errorf("sqlite - Close - s.DB.Close: %w", err)
	}

	return nil
}
