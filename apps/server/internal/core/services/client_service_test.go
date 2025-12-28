package services

import (
	"context"
	"testing"

	"github.com/jdiestra/websocket-notification-app/apps/server/internal/core/domain"
	"github.com/jdiestra/websocket-notification-app/apps/server/internal/infrastructure/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// Mock ClientRepository
type MockClientRepository struct {
	mock.Mock
}

func (m *MockClientRepository) Save(ctx context.Context, client *domain.Client) error {
	args := m.Called(ctx, client)
	return args.Error(0)
}

func (m *MockClientRepository) FindByID(ctx context.Context, id string) (*domain.Client, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Client), args.Error(1)
}

func (m *MockClientRepository) FindByUserID(ctx context.Context, userID string) ([]*domain.Client, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.Client), args.Error(1)
}

func (m *MockClientRepository) FindAll(ctx context.Context) ([]*domain.Client, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.Client), args.Error(1)
}

func (m *MockClientRepository) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func TestClientService_Register(t *testing.T) {
	tests := []struct {
		name    string
		userID  string
		setup   func(*MockClientRepository)
		wantErr bool
	}{
		{
			name:   "successful registration",
			userID: "user123",
			setup: func(repo *MockClientRepository) {
				repo.On("Save", mock.Anything, mock.AnythingOfType("*domain.Client")).Return(nil)
			},
			wantErr: false,
		},
		{
			name:    "empty user ID",
			userID:  "",
			setup:   func(repo *MockClientRepository) {},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockClientRepository)
			tt.setup(mockRepo)

			log := logger.New(logger.Config{Level: "debug", Format: "console"})

			svc := NewClientService(mockRepo, log)

			client, err := svc.Register(context.Background(), tt.userID)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, client)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, client)
				assert.Equal(t, tt.userID, client.UserID)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestClientService_Unregister(t *testing.T) {
	tests := []struct {
		name     string
		clientID string
		setup    func(*MockClientRepository)
		wantErr  bool
	}{
		{
			name:     "successful unregister",
			clientID: "client-123",
			setup: func(repo *MockClientRepository) {
				repo.On("Delete", mock.Anything, "client-123").Return(nil)
			},
			wantErr: false,
		},
		{
			name:     "client not found",
			clientID: "nonexistent",
			setup: func(repo *MockClientRepository) {
				repo.On("Delete", mock.Anything, "nonexistent").Return(domain.ErrClientNotFound)
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockClientRepository)
			tt.setup(mockRepo)

			log := logger.New(logger.Config{Level: "debug", Format: "console"})

			svc := NewClientService(mockRepo, log)

			err := svc.Unregister(context.Background(), tt.clientID)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestClientService_GetByID(t *testing.T) {
	tests := []struct {
		name     string
		clientID string
		setup    func(*MockClientRepository)
		want     *domain.Client
		wantErr  bool
	}{
		{
			name:     "client found",
			clientID: "client-123",
			setup: func(repo *MockClientRepository) {
				repo.On("FindByID", mock.Anything, "client-123").Return(&domain.Client{
					ID:     "client-123",
					UserID: "user123",
				}, nil)
			},
			want: &domain.Client{
				ID:     "client-123",
				UserID: "user123",
			},
			wantErr: false,
		},
		{
			name:     "client not found",
			clientID: "nonexistent",
			setup: func(repo *MockClientRepository) {
				repo.On("FindByID", mock.Anything, "nonexistent").Return(nil, domain.ErrClientNotFound)
			},
			want:    nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockClientRepository)
			tt.setup(mockRepo)

			log := logger.New(logger.Config{Level: "debug", Format: "console"})

			svc := NewClientService(mockRepo, log)

			client, err := svc.GetByID(context.Background(), tt.clientID)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want.ID, client.ID)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestClientService_GetByUserID(t *testing.T) {
	tests := []struct {
		name    string
		userID  string
		setup   func(*MockClientRepository)
		want    []*domain.Client
		wantErr bool
	}{
		{
			name:   "clients found",
			userID: "user123",
			setup: func(repo *MockClientRepository) {
				repo.On("FindByUserID", mock.Anything, "user123").Return([]*domain.Client{
					{ID: "client-1", UserID: "user123"},
					{ID: "client-2", UserID: "user123"},
				}, nil)
			},
			want: []*domain.Client{
				{ID: "client-1", UserID: "user123"},
				{ID: "client-2", UserID: "user123"},
			},
			wantErr: false,
		},
		{
			name:   "no clients for user",
			userID: "user456",
			setup: func(repo *MockClientRepository) {
				repo.On("FindByUserID", mock.Anything, "user456").Return([]*domain.Client{}, nil)
			},
			want:    []*domain.Client{},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockClientRepository)
			tt.setup(mockRepo)

			log := logger.New(logger.Config{Level: "debug", Format: "console"})

			svc := NewClientService(mockRepo, log)

			clients, err := svc.GetByUserID(context.Background(), tt.userID)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Len(t, clients, len(tt.want))
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestClientService_GetAll(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(*MockClientRepository)
		want    []*domain.Client
		wantErr bool
	}{
		{
			name: "clients found",
			setup: func(repo *MockClientRepository) {
				repo.On("FindAll", mock.Anything).Return([]*domain.Client{
					{ID: "client-1", UserID: "user123"},
					{ID: "client-2", UserID: "user456"},
				}, nil)
			},
			want: []*domain.Client{
				{ID: "client-1", UserID: "user123"},
				{ID: "client-2", UserID: "user456"},
			},
			wantErr: false,
		},
		{
			name: "no clients",
			setup: func(repo *MockClientRepository) {
				repo.On("FindAll", mock.Anything).Return([]*domain.Client{}, nil)
			},
			want:    []*domain.Client{},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockClientRepository)
			tt.setup(mockRepo)

			log := logger.New(logger.Config{Level: "debug", Format: "console"})

			svc := NewClientService(mockRepo, log)

			clients, err := svc.GetAll(context.Background())

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Len(t, clients, len(tt.want))
			}

			mockRepo.AssertExpectations(t)
		})
	}
}
