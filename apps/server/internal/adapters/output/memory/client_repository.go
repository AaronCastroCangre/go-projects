package memory

import (
	"context"
	"sync"

	"github.com/jdiestra/websocket-notification-app/apps/server/internal/core/domain"
	"github.com/jdiestra/websocket-notification-app/apps/server/internal/core/ports/output"
)

type clientRepository struct {
	mu      sync.RWMutex
	clients map[string]*domain.Client
}

func NewClientRepository() output.ClientRepository {
	return &clientRepository{
		clients: make(map[string]*domain.Client),
	}
}

func (r *clientRepository) Save(ctx context.Context, client *domain.Client) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.clients[client.ID]; exists {
		return domain.ErrDuplicateClient
	}

	r.clients[client.ID] = client
	return nil
}

func (r *clientRepository) FindByID(ctx context.Context, id string) (*domain.Client, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	client, exists := r.clients[id]
	if !exists {
		return nil, domain.ErrClientNotFound
	}

	return client, nil
}

func (r *clientRepository) FindByUserID(ctx context.Context, userID string) ([]*domain.Client, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []*domain.Client
	for _, client := range r.clients {
		if client.UserID == userID {
			result = append(result, client)
		}
	}

	return result, nil
}

func (r *clientRepository) FindAll(ctx context.Context) ([]*domain.Client, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]*domain.Client, 0, len(r.clients))
	for _, client := range r.clients {
		result = append(result, client)
	}

	return result, nil
}

func (r *clientRepository) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.clients[id]; !exists {
		return domain.ErrClientNotFound
	}

	delete(r.clients, id)
	return nil
}
