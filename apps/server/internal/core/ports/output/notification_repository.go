package output

import (
	"context"

	"github.com/jdiestra/websocket-notification-app/apps/server/internal/core/domain"
)

type NotificationRepository interface {
	Save(ctx context.Context, notification *domain.Notification) error
	FindByID(ctx context.Context, id string) (*domain.Notification, error)
	FindByUserID(ctx context.Context, userID string) ([]*domain.Notification, error)
	FindAll(ctx context.Context) ([]*domain.Notification, error)
	Update(ctx context.Context, notification *domain.Notification) error
	Delete(ctx context.Context, id string) error
}
