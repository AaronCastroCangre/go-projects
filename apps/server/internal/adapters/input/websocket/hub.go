package websocket

import (
	"encoding/json"
	"sync"

	"github.com/jdiestra/websocket-notification-app/apps/server/internal/core/domain"
	"github.com/jdiestra/websocket-notification-app/apps/server/internal/core/ports/output"
	"github.com/jdiestra/websocket-notification-app/apps/server/internal/infrastructure/logger"
)

type Hub struct {
	clients    map[*Client]bool
	userIndex  map[string]map[*Client]bool // userID -> clients
	register   chan *Client
	unregister chan *Client
	broadcast  chan *broadcastMessage
	logger     *logger.Logger
	mu         sync.RWMutex
	done       chan struct{}
}

type broadcastMessage struct {
	userID  string
	message []byte
}

func NewHub(log *logger.Logger) *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		userIndex:  make(map[string]map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan *broadcastMessage, 256),
		logger:     log.WithComponent("websocket_hub"),
		done:       make(chan struct{}),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.registerClient(client)

		case client := <-h.unregister:
			h.unregisterClient(client)

		case msg := <-h.broadcast:
			h.broadcastMessage(msg)

		case <-h.done:
			h.closeAllClients()
			return
		}
	}
}

func (h *Hub) Stop() {
	close(h.done)
}

func (h *Hub) Register(client *Client) {
	h.register <- client
}

func (h *Hub) Unregister(client *Client) {
	h.unregister <- client
}

func (h *Hub) registerClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.clients[client] = true

	if client.UserID != "" {
		if _, ok := h.userIndex[client.UserID]; !ok {
			h.userIndex[client.UserID] = make(map[*Client]bool)
		}
		h.userIndex[client.UserID][client] = true
	}

	h.logger.Info().
		Str("client_id", client.ID).
		Str("user_id", client.UserID).
		Int("total_clients", len(h.clients)).
		Msg("client registered")
}

func (h *Hub) unregisterClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if _, ok := h.clients[client]; ok {
		delete(h.clients, client)

		if client.UserID != "" {
			if userClients, ok := h.userIndex[client.UserID]; ok {
				delete(userClients, client)
				if len(userClients) == 0 {
					delete(h.userIndex, client.UserID)
				}
			}
		}

		h.logger.Info().
			Str("client_id", client.ID).
			Str("user_id", client.UserID).
			Int("total_clients", len(h.clients)).
			Msg("client unregistered")
	}
}

func (h *Hub) broadcastMessage(msg *broadcastMessage) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if msg.userID != "" {
		// Send to specific user
		if userClients, ok := h.userIndex[msg.userID]; ok {
			for client := range userClients {
				client.Send(msg.message)
			}
		}
	} else {
		// Broadcast to all
		for client := range h.clients {
			client.Send(msg.message)
		}
	}
}

func (h *Hub) closeAllClients() {
	h.mu.Lock()
	defer h.mu.Unlock()

	for client := range h.clients {
		client.Close()
		delete(h.clients, client)
	}
	h.userIndex = make(map[string]map[*Client]bool)
}

// BroadcastToUser sends a notification to all clients of a specific user
func (h *Hub) BroadcastToUser(userID string, notification *domain.Notification) error {
	msg, err := NewNotificationMessage(notification)
	if err != nil {
		return err
	}

	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	h.broadcast <- &broadcastMessage{
		userID:  userID,
		message: data,
	}

	h.logger.Debug().
		Str("user_id", userID).
		Str("notification_id", notification.ID).
		Msg("notification broadcasted to user")

	return nil
}

// BroadcastToAll sends a notification to all connected clients
func (h *Hub) BroadcastToAll(notification *domain.Notification) error {
	msg, err := NewNotificationMessage(notification)
	if err != nil {
		return err
	}

	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	h.broadcast <- &broadcastMessage{
		userID:  "",
		message: data,
	}

	h.logger.Debug().
		Str("notification_id", notification.ID).
		Msg("notification broadcasted to all")

	return nil
}

// GetConnectedClients returns the number of connected clients
func (h *Hub) GetConnectedClients() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

// GetUserClients returns the number of clients for a specific user
func (h *Hub) GetUserClients(userID string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if userClients, ok := h.userIndex[userID]; ok {
		return len(userClients)
	}
	return 0
}

// Ensure Hub implements Broadcaster interface
var _ output.Broadcaster = (*Hub)(nil)
