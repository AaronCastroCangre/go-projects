package websocket

import (
	"testing"
	"time"

	"github.com/jdiestra/websocket-notification-app/apps/server/internal/core/domain"
	"github.com/jdiestra/websocket-notification-app/apps/server/internal/infrastructure/logger"
	"github.com/stretchr/testify/assert"
)

func TestHub_RegisterUnregister(t *testing.T) {
	log := logger.New(logger.Config{Level: "debug", Format: "console"})
	hub := NewHub(log)

	go hub.Run()
	defer hub.Stop()

	// Create mock client
	client := &Client{
		ID:       "client-123",
		UserID:   "user-123",
		hub:      hub,
		send:     make(chan []byte, 256),
		isClosed: false,
	}

	// Register client
	hub.Register(client)
	time.Sleep(10 * time.Millisecond) // Wait for registration

	assert.Equal(t, 1, hub.GetConnectedClients())
	assert.Equal(t, 1, hub.GetUserClients("user-123"))

	// Unregister client
	hub.Unregister(client)
	time.Sleep(10 * time.Millisecond) // Wait for unregistration

	assert.Equal(t, 0, hub.GetConnectedClients())
	assert.Equal(t, 0, hub.GetUserClients("user-123"))
}

func TestHub_BroadcastToUser(t *testing.T) {
	log := logger.New(logger.Config{Level: "debug", Format: "console"})
	hub := NewHub(log)

	go hub.Run()
	defer hub.Stop()

	// Create mock clients
	client1 := &Client{
		ID:       "client-1",
		UserID:   "user-123",
		hub:      hub,
		send:     make(chan []byte, 256),
		isClosed: false,
	}
	client2 := &Client{
		ID:       "client-2",
		UserID:   "user-456",
		hub:      hub,
		send:     make(chan []byte, 256),
		isClosed: false,
	}

	hub.Register(client1)
	hub.Register(client2)
	time.Sleep(10 * time.Millisecond)

	// Broadcast to user-123
	notification := domain.NewNotification("Test", "Body", domain.NotificationTypeInfo, "user-123")
	err := hub.BroadcastToUser("user-123", notification)
	assert.NoError(t, err)

	time.Sleep(10 * time.Millisecond)

	// Check client1 received the message
	select {
	case msg := <-client1.send:
		assert.NotEmpty(t, msg)
	default:
		t.Error("client1 should have received a message")
	}

	// Check client2 did not receive the message
	select {
	case <-client2.send:
		t.Error("client2 should not have received a message")
	default:
		// Expected
	}
}

func TestHub_BroadcastToAll(t *testing.T) {
	log := logger.New(logger.Config{Level: "debug", Format: "console"})
	hub := NewHub(log)

	go hub.Run()
	defer hub.Stop()

	// Create mock clients
	client1 := &Client{
		ID:       "client-1",
		UserID:   "user-123",
		hub:      hub,
		send:     make(chan []byte, 256),
		isClosed: false,
	}
	client2 := &Client{
		ID:       "client-2",
		UserID:   "user-456",
		hub:      hub,
		send:     make(chan []byte, 256),
		isClosed: false,
	}

	hub.Register(client1)
	hub.Register(client2)
	time.Sleep(10 * time.Millisecond)

	// Broadcast to all
	notification := domain.NewNotification("Test", "Body", domain.NotificationTypeInfo, "user-123")
	err := hub.BroadcastToAll(notification)
	assert.NoError(t, err)

	time.Sleep(10 * time.Millisecond)

	// Check both clients received the message
	select {
	case msg := <-client1.send:
		assert.NotEmpty(t, msg)
	default:
		t.Error("client1 should have received a message")
	}

	select {
	case msg := <-client2.send:
		assert.NotEmpty(t, msg)
	default:
		t.Error("client2 should have received a message")
	}
}

func TestHub_MultipleClientsPerUser(t *testing.T) {
	log := logger.New(logger.Config{Level: "debug", Format: "console"})
	hub := NewHub(log)

	go hub.Run()
	defer hub.Stop()

	// Create multiple clients for same user
	client1 := &Client{
		ID:       "client-1",
		UserID:   "user-123",
		hub:      hub,
		send:     make(chan []byte, 256),
		isClosed: false,
	}
	client2 := &Client{
		ID:       "client-2",
		UserID:   "user-123",
		hub:      hub,
		send:     make(chan []byte, 256),
		isClosed: false,
	}

	hub.Register(client1)
	hub.Register(client2)
	time.Sleep(10 * time.Millisecond)

	assert.Equal(t, 2, hub.GetConnectedClients())
	assert.Equal(t, 2, hub.GetUserClients("user-123"))

	// Broadcast to user-123 should reach both clients
	notification := domain.NewNotification("Test", "Body", domain.NotificationTypeInfo, "user-123")
	err := hub.BroadcastToUser("user-123", notification)
	assert.NoError(t, err)

	time.Sleep(10 * time.Millisecond)

	// Both clients should have received the message
	select {
	case msg := <-client1.send:
		assert.NotEmpty(t, msg)
	default:
		t.Error("client1 should have received a message")
	}

	select {
	case msg := <-client2.send:
		assert.NotEmpty(t, msg)
	default:
		t.Error("client2 should have received a message")
	}
}
