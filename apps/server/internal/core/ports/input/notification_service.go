package input

import (
	"context"

	"github.com/jdiestra/websocket-notification-app/apps/server/internal/core/domain"
)

type NotificationService interface {
	Create(ctx context.Context, req CreateNotificationRequest) (*domain.Notification, error)
	GetByID(ctx context.Context, id string) (*domain.Notification, error)
	GetByUserID(ctx context.Context, userID string) ([]*domain.Notification, error)
	GetAll(ctx context.Context) ([]*domain.Notification, error)
	MarkAsRead(ctx context.Context, id string) (*domain.Notification, error)
	Delete(ctx context.Context, id string) error
}

type CreateNotificationRequest struct {
	Title  string `json:"title" validate:"required,min=1,max=200"`
	Body   string `json:"body" validate:"required,min=1,max=1000"`
	Type   string `json:"type" validate:"required,oneof=info warning error success"`
	UserID string `json:"user_id" validate:"required"`
}
