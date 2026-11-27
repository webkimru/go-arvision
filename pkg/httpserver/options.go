package httpserver

import (
	"net"
	"time"
)

// Option configures a Server instance during initialization.
type Option func(*Server)

// Port overrides the default listening port (e.g., "8080").
func Port(port string) Option {
	return func(s *Server) {
		s.server.Addr = net.JoinHostPort("", port)
	}
}

// ReadHeaderTimeout sets the maximum duration allowed to read request headers.
func ReadHeaderTimeout(timeout time.Duration) Option {
	return func(s *Server) {
		s.server.ReadHeaderTimeout = timeout
	}
}

// ReadTimeout sets the maximum duration for reading the entire request, including the body.
func ReadTimeout(timeout time.Duration) Option {
	return func(s *Server) {
		s.server.ReadTimeout = timeout
	}
}

// WriteTimeout sets the maximum duration before timing out writes of the response.
func WriteTimeout(timeout time.Duration) Option {
	return func(s *Server) {
		s.server.WriteTimeout = timeout
	}
}

// ShutdownTimeout sets how long Shutdown waits for active connections to finish before forcing closure.
func ShutdownTimeout(timeout time.Duration) Option {
	return func(s *Server) {
		s.shutdownTimeout = timeout
	}
}
