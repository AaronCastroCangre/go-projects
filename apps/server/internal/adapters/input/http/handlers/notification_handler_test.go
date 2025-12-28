package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jdiestra/websocket-notification-app/apps/server/internal/core/domain"
	"github.com/jdiestra/websocket-notification-app/apps/server/internal/core/ports/input"
	"github.com/jdiestra/websocket-notification-app/apps/server/internal/infrastructure/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// Mock NotificationService
type MockNotificationService struct {
	mock.Mock
}

func (m *MockNotificationService) Create(ctx context.Context, req input.CreateNotificationRequest) (*domain.Notification, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Notification), args.Error(1)
}

func (m *MockNotificationService) GetByID(ctx context.Context, id string) (*domain.Notification, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Notification), args.Error(1)
}

func (m *MockNotificationService) GetByUserID(ctx context.Context, userID string) ([]*domain.Notification, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.Notification), args.Error(1)
}

func (m *MockNotificationService) GetAll(ctx context.Context) ([]*domain.Notification, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.Notification), args.Error(1)
}

func (m *MockNotificationService) MarkAsRead(ctx context.Context, id string) (*domain.Notification, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Notification), args.Error(1)
}

func (m *MockNotificationService) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func TestNotificationHandler_Create(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		setup          func(*MockNotificationService)
		expectedStatus int
	}{
		{
			name: "successful creation",
			requestBody: input.CreateNotificationRequest{
				Title:  "Test Title",
				Body:   "Test Body",
				Type:   "info",
				UserID: "user123",
			},
			setup: func(svc *MockNotificationService) {
				svc.On("Create", mock.Anything, mock.AnythingOfType("input.CreateNotificationRequest")).Return(&domain.Notification{
					ID:     "notif-123",
					Title:  "Test Title",
					Body:   "Test Body",
					Type:   domain.NotificationTypeInfo,
					UserID: "user123",
				}, nil)
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "invalid request body",
			requestBody:    "invalid json",
			setup:          func(svc *MockNotificationService) {},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockNotificationService)
			tt.setup(mockService)

			log := logger.New(logger.Config{Level: "debug", Format: "console"})
			handler := NewNotificationHandler(mockService, log)

			body, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/notifications", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			rr := httptest.NewRecorder()

			handler.Create(rr, req)

			assert.Equal(t, tt.expectedStatus, rr.Code)
			mockService.AssertExpectations(t)
		})
	}
}

func TestNotificationHandler_GetByID(t *testing.T) {
	tests := []struct {
		name           string
		id             string
		setup          func(*MockNotificationService)
		expectedStatus int
	}{
		{
			name: "notification found",
			id:   "notif-123",
			setup: func(svc *MockNotificationService) {
				svc.On("GetByID", mock.Anything, "notif-123").Return(&domain.Notification{
					ID:     "notif-123",
					Title:  "Test",
					UserID: "user123",
				}, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "notification not found",
			id:   "nonexistent",
			setup: func(svc *MockNotificationService) {
				svc.On("GetByID", mock.Anything, "nonexistent").Return(nil, domain.ErrNotificationNotFound)
			},
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockNotificationService)
			tt.setup(mockService)

			log := logger.New(logger.Config{Level: "debug", Format: "console"})
			handler := NewNotificationHandler(mockService, log)

			req := httptest.NewRequest(http.MethodGet, "/api/v1/notifications/"+tt.id, nil)
			rr := httptest.NewRecorder()

			// Create chi context with URL params
			rctx := chi.NewRouteContext()
			rctx.URLParams.Add("id", tt.id)
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

			handler.GetByID(rr, req)

			assert.Equal(t, tt.expectedStatus, rr.Code)
			mockService.AssertExpectations(t)
		})
	}
}

func TestNotificationHandler_Delete(t *testing.T) {
	tests := []struct {
		name           string
		id             string
		setup          func(*MockNotificationService)
		expectedStatus int
	}{
		{
			name: "successful deletion",
			id:   "notif-123",
			setup: func(svc *MockNotificationService) {
				svc.On("Delete", mock.Anything, "notif-123").Return(nil)
			},
			expectedStatus: http.StatusNoContent,
		},
		{
			name: "notification not found",
			id:   "nonexistent",
			setup: func(svc *MockNotificationService) {
				svc.On("Delete", mock.Anything, "nonexistent").Return(domain.ErrNotificationNotFound)
			},
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockNotificationService)
			tt.setup(mockService)

			log := logger.New(logger.Config{Level: "debug", Format: "console"})
			handler := NewNotificationHandler(mockService, log)

			req := httptest.NewRequest(http.MethodDelete, "/api/v1/notifications/"+tt.id, nil)
			rr := httptest.NewRecorder()

			// Create chi context with URL params
			rctx := chi.NewRouteContext()
			rctx.URLParams.Add("id", tt.id)
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

			handler.Delete(rr, req)

			assert.Equal(t, tt.expectedStatus, rr.Code)
			mockService.AssertExpectations(t)
		})
	}
}
