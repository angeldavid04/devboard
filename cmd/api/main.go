// Package main
package main

import (
	"os"

	"github.com/angeldavid04/devboard/internal/handler"
	"github.com/angeldavid04/devboard/internal/logger"
	"github.com/angeldavid04/devboard/internal/middlewares"
	"github.com/angeldavid04/devboard/internal/server"
)

func main() {
	logger := logger.New(logger.DefaultConfig())

	srv := server.New(":8080", logger)

	srv.Use(middlewares.Recovery(logger))
	srv.Use(middlewares.Logger(logger))

	healthHandler := handler.NewHealthHandler()

	srv.RegisterRoutes("GET /health", healthHandler)
	srv.RegisterRoutes("GET /ready", healthHandler)

	if err := srv.Start(); err != nil {
		logger.Error("error fatal", "error", err)
		os.Exit(1)
	}
}
