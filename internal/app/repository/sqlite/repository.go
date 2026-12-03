// Package sqlite implements persistent storage for portfolio items, pages, and inquiries.
package sqlite

import (
	"database/sql"
	"errors"
)

// ErrNotFound is returned when a requested page or portfolio work does not exist.
var ErrNotFound = errors.New("record not found")

// Repository provides SQLite data access methods grouped by domain entity.
type Repository struct {
	db *sql.DB
}

// New creates a Repository backed by the given SQLite connection.
func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}
