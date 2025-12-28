package handlers

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	ws "github.com/jdiestra/websocket-notification-app/apps/server/internal/adapters/input/websocket"
	"github.com/jdiestra/websocket-notification-app/apps/server/internal/infrastructure/config"
	"github.com/jdiestra/websocket-notification-app/apps/server/internal/infrastructure/logger"
)

type WebSocketHandler struct {
	hub      *ws.Hub
	upgrader websocket.Upgrader
	config   config.WebSocketConfig
	logger   *logger.Logger
}

func NewWebSocketHandler(hub *ws.Hub, cfg config.WebSocketConfig, log *logger.Logger) *WebSocketHandler {
	return &WebSocketHandler{
		hub: hub,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  cfg.ReadBufferSize,
			WriteBufferSize: cfg.WriteBufferSize,
			CheckOrigin: func(r *http.Request) bool {
				return true // Allow all origins for development
			},
		},
		config: cfg,
		logger: log.WithComponent("websocket_handler"),
	}
}

func (h *WebSocketHandler) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		h.logger.Error().Err(err).Msg("failed to upgrade connection")
		return
	}

	// Get user ID from query params (optional)
	userID := r.URL.Query().Get("user_id")
	clientID := uuid.New().String()

	client := ws.NewClient(clientID, userID, h.hub, conn, h.config, h.logger)

	// Register client with hub
	h.hub.Register(client)

	h.logger.Info().
		Str("client_id", clientID).
		Str("user_id", userID).
		Str("remote_addr", r.RemoteAddr).
		Msg("websocket connection established")

	// Start read and write pumps in goroutines
	go client.WritePump()
	go client.ReadPump()
}
