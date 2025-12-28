package services

import (
	"context"
	"testing"

	"github.com/jdiestra/websocket-notification-app/apps/server/internal/core/domain"
	"github.com/jdiestra/websocket-notification-app/apps/server/internal/core/ports/input"
	"github.com/jdiestra/websocket-notification-app/apps/server/internal/infrastructure/logger"
	"github.com/jdiestra/websocket-notification-app/apps/server/internal/infrastructure/validator"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// Mock NotificationRepository
type MockNotificationRepository struct {
	mock.Mock
}

func (m *MockNotificationRepository) Save(ctx context.Context, notification *domain.Notification) error {
	args := m.Called(ctx, notification)
	return args.Error(0)
}

func (m *MockNotificationRepository) FindByID(ctx context.Context, id string) (*domain.Notification, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Notification), args.Error(1)
}

func (m *MockNotificationRepository) FindByUserID(ctx context.Context, userID string) ([]*domain.Notification, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.Notification), args.Error(1)
}

func (m *MockNotificationRepository) FindAll(ctx context.Context) ([]*domain.Notification, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.Notification), args.Error(1)
}

func (m *MockNotificationRepository) Update(ctx context.Context, notification *domain.Notification) error {
	args := m.Called(ctx, notification)
	return args.Error(0)
}

func (m *MockNotificationRepository) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// Mock Broadcaster
type MockBroadcaster struct {
	mock.Mock
}

func (m *MockBroadcaster) BroadcastToUser(userID string, notification *domain.Notification) error {
	args := m.Called(userID, notification)
	return args.Error(0)
}

func (m *MockBroadcaster) BroadcastToAll(notification *domain.Notification) error {
	args := m.Called(notification)
	return args.Error(0)
}

func TestNotificationService_Create(t *testing.T) {
	tests := []struct {
		name    string
		req     input.CreateNotificationRequest
		setup   func(*MockNotificationRepository, *MockBroadcaster)
		wantErr bool
	}{
		{
			name: "successful creation",
			req: input.CreateNotificationRequest{
				Title:  "Test Title",
				Body:   "Test Body",
				Type:   "info",
				UserID: "user123",
			},
			setup: func(repo *MockNotificationRepository, bc *MockBroadcaster) {
				repo.On("Save", mock.Anything, mock.AnythingOfType("*domain.Notification")).Return(nil)
				bc.On("BroadcastToUser", "user123", mock.AnythingOfType("*domain.Notification")).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "validation error - missing title",
			req: input.CreateNotificationRequest{
				Title:  "",
				Body:   "Test Body",
				Type:   "info",
				UserID: "user123",
			},
			setup:   func(repo *MockNotificationRepository, bc *MockBroadcaster) {},
			wantErr: true,
		},
		{
			name: "validation error - invalid type",
			req: input.CreateNotificationRequest{
				Title:  "Test Title",
				Body:   "Test Body",
				Type:   "invalid",
				UserID: "user123",
			},
			setup:   func(repo *MockNotificationRepository, bc *MockBroadcaster) {},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockNotificationRepository)
			mockBroadcaster := new(MockBroadcaster)
			tt.setup(mockRepo, mockBroadcaster)

			log := logger.New(logger.Config{Level: "debug", Format: "console"})
			v := validator.New()

			svc := NewNotificationService(mockRepo, mockBroadcaster, v, log)

			notification, err := svc.Create(context.Background(), tt.req)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, notification)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, notification)
				assert.Equal(t, tt.req.Title, notification.Title)
				assert.Equal(t, tt.req.Body, notification.Body)
				assert.Equal(t, tt.req.UserID, notification.UserID)
			}

			mockRepo.AssertExpectations(t)
			mockBroadcaster.AssertExpectations(t)
		})
	}
}

func TestNotificationService_GetByID(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		setup   func(*MockNotificationRepository)
		want    *domain.Notification
		wantErr bool
	}{
		{
			name: "notification found",
			id:   "notif-123",
			setup: func(repo *MockNotificationRepository) {
				repo.On("FindByID", mock.Anything, "notif-123").Return(&domain.Notification{
					ID:     "notif-123",
					Title:  "Test",
					Body:   "Body",
					UserID: "user123",
				}, nil)
			},
			want: &domain.Notification{
				ID:     "notif-123",
				Title:  "Test",
				Body:   "Body",
				UserID: "user123",
			},
			wantErr: false,
		},
		{
			name: "notification not found",
			id:   "nonexistent",
			setup: func(repo *MockNotificationRepository) {
				repo.On("FindByID", mock.Anything, "nonexistent").Return(nil, domain.ErrNotificationNotFound)
			},
			want:    nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockNotificationRepository)
			tt.setup(mockRepo)

			log := logger.New(logger.Config{Level: "debug", Format: "console"})
			v := validator.New()

			svc := NewNotificationService(mockRepo, nil, v, log)

			notification, err := svc.GetByID(context.Background(), tt.id)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want.ID, notification.ID)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestNotificationService_MarkAsRead(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		setup   func(*MockNotificationRepository)
		wantErr bool
	}{
		{
			name: "successful mark as read",
			id:   "notif-123",
			setup: func(repo *MockNotificationRepository) {
				notification := &domain.Notification{
					ID:     "notif-123",
					Title:  "Test",
					Body:   "Body",
					UserID: "user123",
					Read:   false,
				}
				repo.On("FindByID", mock.Anything, "notif-123").Return(notification, nil)
				repo.On("Update", mock.Anything, mock.AnythingOfType("*domain.Notification")).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "notification not found",
			id:   "nonexistent",
			setup: func(repo *MockNotificationRepository) {
				repo.On("FindByID", mock.Anything, "nonexistent").Return(nil, domain.ErrNotificationNotFound)
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockNotificationRepository)
			tt.setup(mockRepo)

			log := logger.New(logger.Config{Level: "debug", Format: "console"})
			v := validator.New()

			svc := NewNotificationService(mockRepo, nil, v, log)

			notification, err := svc.MarkAsRead(context.Background(), tt.id)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.True(t, notification.Read)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestNotificationService_Delete(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		setup   func(*MockNotificationRepository)
		wantErr bool
	}{
		{
			name: "successful deletion",
			id:   "notif-123",
			setup: func(repo *MockNotificationRepository) {
				repo.On("Delete", mock.Anything, "notif-123").Return(nil)
			},
			wantErr: false,
		},
		{
			name: "notification not found",
			id:   "nonexistent",
			setup: func(repo *MockNotificationRepository) {
				repo.On("Delete", mock.Anything, "nonexistent").Return(domain.ErrNotificationNotFound)
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockNotificationRepository)
			tt.setup(mockRepo)

			log := logger.New(logger.Config{Level: "debug", Format: "console"})
			v := validator.New()

			svc := NewNotificationService(mockRepo, nil, v, log)

			err := svc.Delete(context.Background(), tt.id)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}
