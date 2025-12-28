package memory

import (
	"context"
	"testing"

	"github.com/jdiestra/websocket-notification-app/apps/server/internal/core/domain"
	"github.com/stretchr/testify/assert"
)

func TestClientRepository_Save(t *testing.T) {
	tests := []struct {
		name        string
		client      *domain.Client
		setup       func(*clientRepository)
		wantErr     bool
		expectedErr error
	}{
		{
			name:    "successful save",
			client:  domain.NewClient("user123"),
			setup:   func(r *clientRepository) {},
			wantErr: false,
		},
		{
			name: "duplicate client",
			client: &domain.Client{
				ID:     "existing-id",
				UserID: "user123",
			},
			setup: func(r *clientRepository) {
				r.clients["existing-id"] = &domain.Client{ID: "existing-id"}
			},
			wantErr:     true,
			expectedErr: domain.ErrDuplicateClient,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &clientRepository{
				clients: make(map[string]*domain.Client),
			}
			tt.setup(repo)

			err := repo.Save(context.Background(), tt.client)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedErr, err)
			} else {
				assert.NoError(t, err)
				assert.Contains(t, repo.clients, tt.client.ID)
			}
		})
	}
}

func TestClientRepository_FindByID(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		setup   func(*clientRepository)
		wantErr bool
	}{
		{
			name: "client found",
			id:   "client-123",
			setup: func(r *clientRepository) {
				r.clients["client-123"] = &domain.Client{
					ID:     "client-123",
					UserID: "user123",
				}
			},
			wantErr: false,
		},
		{
			name:    "client not found",
			id:      "nonexistent",
			setup:   func(r *clientRepository) {},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &clientRepository{
				clients: make(map[string]*domain.Client),
			}
			tt.setup(repo)

			client, err := repo.FindByID(context.Background(), tt.id)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, client)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, client)
				assert.Equal(t, tt.id, client.ID)
			}
		})
	}
}

func TestClientRepository_FindByUserID(t *testing.T) {
	tests := []struct {
		name          string
		userID        string
		setup         func(*clientRepository)
		expectedCount int
	}{
		{
			name:   "clients found",
			userID: "user123",
			setup: func(r *clientRepository) {
				r.clients["client-1"] = &domain.Client{ID: "client-1", UserID: "user123"}
				r.clients["client-2"] = &domain.Client{ID: "client-2", UserID: "user123"}
				r.clients["client-3"] = &domain.Client{ID: "client-3", UserID: "user456"}
			},
			expectedCount: 2,
		},
		{
			name:   "no clients for user",
			userID: "user999",
			setup: func(r *clientRepository) {
				r.clients["client-1"] = &domain.Client{ID: "client-1", UserID: "user123"}
			},
			expectedCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &clientRepository{
				clients: make(map[string]*domain.Client),
			}
			tt.setup(repo)

			clients, err := repo.FindByUserID(context.Background(), tt.userID)

			assert.NoError(t, err)
			assert.Len(t, clients, tt.expectedCount)
		})
	}
}

func TestClientRepository_FindAll(t *testing.T) {
	tests := []struct {
		name          string
		setup         func(*clientRepository)
		expectedCount int
	}{
		{
			name: "multiple clients",
			setup: func(r *clientRepository) {
				r.clients["client-1"] = &domain.Client{ID: "client-1"}
				r.clients["client-2"] = &domain.Client{ID: "client-2"}
			},
			expectedCount: 2,
		},
		{
			name:          "empty repository",
			setup:         func(r *clientRepository) {},
			expectedCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &clientRepository{
				clients: make(map[string]*domain.Client),
			}
			tt.setup(repo)

			clients, err := repo.FindAll(context.Background())

			assert.NoError(t, err)
			assert.Len(t, clients, tt.expectedCount)
		})
	}
}

func TestClientRepository_Delete(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		setup   func(*clientRepository)
		wantErr bool
	}{
		{
			name: "successful delete",
			id:   "client-123",
			setup: func(r *clientRepository) {
				r.clients["client-123"] = &domain.Client{ID: "client-123"}
			},
			wantErr: false,
		},
		{
			name:    "client not found",
			id:      "nonexistent",
			setup:   func(r *clientRepository) {},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &clientRepository{
				clients: make(map[string]*domain.Client),
			}
			tt.setup(repo)

			err := repo.Delete(context.Background(), tt.id)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.NotContains(t, repo.clients, tt.id)
			}
		})
	}
}
