package httpserver

import (
	"net/http"
	"time"
)

// Option
type Option func(*Server)

// WithAddress
func WithAddress(addr string) Option {
	return func(s *Server) {
		s.server.Addr = addr
	}
}

// WithReadTimeout
func WithReadTimeout(timeout time.Duration) Option {
	return func(s *Server) {
		s.server.ReadTimeout = timeout
	}
}

// WithWriteTimeout
func WithWriteTimeout(timeout time.Duration) Option {
	return func(s *Server) {
		s.server.WriteTimeout = timeout
	}
}

// WithIdleTimeout
func WithIdleTimeout(timeout time.Duration) Option {
	return func(s *Server) {
		s.server.IdleTimeout = timeout
	}
}

// WithShutdownTimeout
func WithShutdownTimeout(timeout time.Duration) Option {
	return func(s *Server) {
		s.shutdownTimeout = timeout
	}
}

// WithMiddleware
func WithMiddleware(mw func(http.Handler) http.Handler) Option {
	return func(s *Server) {
		s.router.Use(mw)
	}
}
