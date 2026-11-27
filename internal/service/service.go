// Package service implements application business logic and orchestrates data access.
package service

// Store defines the persistence contract implemented by repository packages (e.g., SQLite, in-memory).
type Store interface {
	// Project-specific data access methods will be declared here.
}

// Service encapsulates business logic decoupled from HTTP handlers and storage details.
type Service struct {
	store Store
}

// New creates a Service instance backed by the provided Store implementation.
func New(store Store) *Service {
	return &Service{store: store}
}
