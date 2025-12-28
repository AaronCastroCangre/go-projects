package http

import (
	"github.com/go-chi/chi/v5"
	"github.com/jdiestra/websocket-notification-app/apps/server/internal/adapters/input/http/handlers"
	"github.com/jdiestra/websocket-notification-app/apps/server/internal/adapters/input/http/middleware"
	"github.com/jdiestra/websocket-notification-app/apps/server/internal/infrastructure/logger"
)

type Router struct {
	*chi.Mux
}

type RouterConfig struct {
	NotificationHandler *handlers.NotificationHandler
	HealthHandler       *handlers.HealthHandler
	WebSocketHandler    *handlers.WebSocketHandler
	SwaggerHandler      *handlers.SwaggerHandler
	Logger              *logger.Logger
}

func NewRouter(cfg RouterConfig) *Router {
	r := chi.NewRouter()

	// Global middleware
	r.Use(middleware.CORS)
	r.Use(middleware.Recovery(cfg.Logger))
	r.Use(middleware.Logging(cfg.Logger))

	// Health check
	r.Get("/health", cfg.HealthHandler.Health)

	// WebSocket endpoint
	r.Get("/ws", cfg.WebSocketHandler.HandleWebSocket)

	// Documentation endpoints
	r.Get("/docs", cfg.SwaggerHandler.ServeSwaggerUI)
	r.Get("/docs/swagger", cfg.SwaggerHandler.ServeSwaggerUI)
	r.Get("/docs/redoc", cfg.SwaggerHandler.ServeRedocUI)
	r.Get("/docs/openapi.yaml", cfg.SwaggerHandler.ServeOpenAPISpec)
	r.Get("/docs/openapi.json", cfg.SwaggerHandler.ServeOpenAPISpec)

	// API v1 routes
	r.Route("/api/v1", func(r chi.Router) {
		// Notification routes
		r.Route("/notifications", func(r chi.Router) {
			r.Post("/", cfg.NotificationHandler.Create)
			r.Get("/", cfg.NotificationHandler.GetAll)
			r.Get("/{id}", cfg.NotificationHandler.GetByID)
			r.Patch("/{id}/read", cfg.NotificationHandler.MarkAsRead)
			r.Delete("/{id}", cfg.NotificationHandler.Delete)
		})
	})

	return &Router{Mux: r}
}
