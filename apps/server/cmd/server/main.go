package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/jdiestra/websocket-notification-app/apps/server/internal/adapters/input/http"
	"github.com/jdiestra/websocket-notification-app/apps/server/internal/adapters/input/http/handlers"
	"github.com/jdiestra/websocket-notification-app/apps/server/internal/adapters/input/websocket"
	"github.com/jdiestra/websocket-notification-app/apps/server/internal/adapters/output/memory"
	"github.com/jdiestra/websocket-notification-app/apps/server/internal/core/services"
	"github.com/jdiestra/websocket-notification-app/apps/server/internal/infrastructure/config"
	"github.com/jdiestra/websocket-notification-app/apps/server/internal/infrastructure/logger"
	"github.com/jdiestra/websocket-notification-app/apps/server/internal/infrastructure/validator"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		panic("failed to load configuration: " + err.Error())
	}

	// Initialize logger
	log := logger.New(logger.Config{
		Level:  cfg.Log.Level,
		Format: cfg.Log.Format,
	})

	log.Info().Msg("starting Go Socket Project")

	// Initialize validator
	v := validator.New()

	// Initialize repositories (output adapters)
	notificationRepo := memory.NewNotificationRepository()
	clientRepo := memory.NewClientRepository()

	// Initialize WebSocket hub
	wsHub := websocket.NewHub(log)
	go wsHub.Run()

	// Initialize services
	notificationService := services.NewNotificationService(notificationRepo, wsHub, v, log)
	clientService := services.NewClientService(clientRepo, log)

	// Log client service initialization (just to show it's available)
	_ = clientService

	// Initialize handlers
	healthHandler := handlers.NewHealthHandler()
	notificationHandler := handlers.NewNotificationHandler(notificationService, log)
	wsHandler := handlers.NewWebSocketHandler(wsHub, cfg.WebSocket, log)
	swaggerHandler := handlers.NewSwaggerHandler()

	// Initialize router
	router := http.NewRouter(http.RouterConfig{
		NotificationHandler: notificationHandler,
		HealthHandler:       healthHandler,
		WebSocketHandler:    wsHandler,
		SwaggerHandler:      swaggerHandler,
		Logger:              log,
	})

	// Initialize HTTP server
	server := http.NewServer(router, cfg.Server, log)

	// Start server in a goroutine
	go func() {
		if err := server.Start(); err != nil {
			log.Error().Err(err).Msg("server error")
		}
	}()

	log.Info().
		Str("host", cfg.Server.Host).
		Int("port", cfg.Server.Port).
		Msg("server started")

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("shutting down server...")

	// Graceful shutdown
	ctx := context.Background()

	// Stop WebSocket hub
	wsHub.Stop()

	// Shutdown HTTP server
	if err := server.Shutdown(ctx); err != nil {
		log.Error().Err(err).Msg("server forced to shutdown")
	}

	log.Info().Msg("server stopped")
}
