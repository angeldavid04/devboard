package server

import (
	"log/slog"
	"time"
)

type config struct {
	readTimeout       time.Duration
	writeTimeout      time.Duration
	idleTimeout       time.Duration
	readHeaderTimeout time.Duration
	maxHeaderBytes    int
	logger            *slog.Logger
}

// defaultConfig returns the default server configuration.
func defaultConfig() config {
	return config{
		// Without timeouts, a slow connection or multiple connections can overwhelm the server
		readTimeout:       10 * time.Second,
		writeTimeout:      30 * time.Second,
		idleTimeout:       60 * time.Second, // Maximum connection idle time
		readHeaderTimeout: 5 * time.Second,
		maxHeaderBytes:    1 << 20,
		logger:            slog.Default(),
	}
}

// Option modifies the server configuration.
type Option func(*config)

// WithReadTimeout configures the read timeout.
func WithReadTimeout(duration time.Duration) Option {
	return func(c *config) {
		c.readTimeout = duration
	}
}

// WithWriteTimeout configures the write timeout.
func WithWriteTimeout(duration time.Duration) Option {
	return func(c *config) {
		c.writeTimeout = duration
	}
}

// WithIdleTimeout configures the idle timeout.
func WithIdleTimeout(duration time.Duration) Option {
	return func(c *config) {
		c.idleTimeout = duration
	}
}

// WithReadHeaderTimeout configures the read header timeout.
func WithReadHeaderTimeout(duration time.Duration) Option {
	return func(c *config) {
		c.readHeaderTimeout = duration
	}
}

// WithMaxHeaderBytes configures the maximum number of header bytes.
func WithMaxHeaderBytes(bytes int) Option {
	return func(c *config) {
		c.maxHeaderBytes = bytes
	}
}

// WithLogger configures the server logger.
func WithLogger(logger *slog.Logger) Option {
	return func(c *config) {
		c.logger = logger
	}
}
