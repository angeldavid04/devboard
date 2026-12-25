// Package server provides an HTTP server wrapper with explicit timeouts.
package server

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// Server manages the underlying HTTP server and request multiplexer (mux)
type Server struct {
	httpServer *http.Server
	mux        *http.ServeMux
	logger     *slog.Logger
}

// New creates a server configured for addr with conservative read, write,
// header, and idle timeouts.
func New(addr string, logger *slog.Logger) *Server {
	mux := http.NewServeMux() // HTTP router

	httpServer := &http.Server{
		Addr:    addr,
		Handler: mux,

		// Without timeouts, a slow connection or multiple connections can overwhelm the server
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second, // Maximum connection idle time
		ReadHeaderTimeout: 5 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	return &Server{
		httpServer: httpServer,
		mux:        mux,
		logger:     logger,
	}
}

// Start server
func (server *Server) Start() error {
	quit := make(chan os.Signal, 1) // Channel for receiving OS signals
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)

	defer signal.Stop(quit)

	serveErr := make(chan error, 1)
	go func() {
		server.logger.Info("servidor iniciado", slog.String("addr", server.httpServer.Addr))
		if err := server.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			serveErr <- err
		}
	}()

	select { // Listen to both channels: serveErr and quit
	case err := <-serveErr: // Server error
		return err
	case sig := <-quit: // Shutdown signal
		server.logger.Info("señal recibida, iniciando shutdown",
			slog.String("signal", sig.String()))
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.httpServer.Shutdown(ctx); err != nil {
		server.logger.Error("error en shutdown", slog.Any("error", err))
		return err
	}

	server.logger.Info("Servidor detenido correctamente")

	return nil
}

// RegisterRoutes register a route with a handler
func (server *Server) RegisterRoutes(pattern string, handler http.Handler) {
	server.mux.Handle(pattern, handler)
}

// ServeHTTP server
func (server *Server) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	server.mux.ServeHTTP(writer, request)
}

// Use function for middlewares
func (server *Server) Use(middleware func(http.Handler) http.Handler) {
	server.httpServer.Handler = middleware(server.httpServer.Handler)
}
