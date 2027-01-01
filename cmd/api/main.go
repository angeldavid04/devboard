// Package main
package main

import (
	"log/slog"
	"os"
	"time"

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
	// 1. Load environment configuration
	env := os.Getenv("GO_ENV")
	slog.Info("entorno cargado", "GO_ENV", env)

	// 2. Configure logger
	var log *slog.Logger
	if env == "production" {
		log = logger.New(logger.ProductionConfig())
	} else {
		log = logger.New(logger.DefaultConfig())
	}

	// 3. Shared dependencies
	/* validate := validator.New()
	notifier := notification.NewLogNotifier(log)
	_ = notifier */

	// 4. Create server with functional options
	srv := server.New(":8080",
		server.WithLogger(log),
		server.WithReadTimeout(15*time.Second),
		server.WithWriteTimeout(30*time.Second),
	)

	// 5. Handlers
	healthHandler := handler.NewHealthHandler()

	// 6. Register routes
	srv.RegisterRoutes("GET /docs/", httpSwagger.WrapHandler)
	srv.RegisterRoutes("GET /health", healthHandler)

	// 7. Middleware chain
	srv.UseChain(
		middlewares.Recovery(log),
		middlewares.Logger(log),
	)

	// 8. Start with graceful shutdown
	if err := srv.Start(); err != nil {
		log.Error("error fatal", "error", err)
		os.Exit(1)
	}
}
