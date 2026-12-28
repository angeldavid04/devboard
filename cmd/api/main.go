// Package main
package main

import (
	"os"

	_ "github.com/angeldavid04/devboard/docs"
	"github.com/angeldavid04/devboard/internal/handler"
	"github.com/angeldavid04/devboard/internal/logger"
	"github.com/angeldavid04/devboard/internal/middlewares"
	"github.com/angeldavid04/devboard/internal/server"
	httpSwagger "github.com/swaggo/http-swagger"
)

// @title Devboard API
// @version 1.0
// @description API REST for project management
// @contact.name Support Angel López
// @host localhost:8080
// @BasePath /api/v1
func main() {
	logger := logger.New(logger.DefaultConfig())

	srv := server.New(":8080", logger)

	srv.Use(middlewares.Recovery(logger))
	srv.Use(middlewares.Logger(logger))

	healthHandler := handler.NewHealthHandler()

	srv.RegisterRoutes("GET /docs/", httpSwagger.WrapHandler)
	srv.RegisterRoutes("GET /health", healthHandler)
	srv.RegisterRoutes("GET /ready", healthHandler)

	if err := srv.Start(); err != nil {
		logger.Error("error fatal", "error", err)
		os.Exit(1)
	}
}
