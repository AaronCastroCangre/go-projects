package output

import (
	"context"

	"github.com/jdiestra/websocket-notification-app/apps/server/internal/core/domain"
)

type ClientRepository interface {
	Save(ctx context.Context, client *domain.Client) error
	FindByID(ctx context.Context, id string) (*domain.Client, error)
	FindByUserID(ctx context.Context, userID string) ([]*domain.Client, error)
	FindAll(ctx context.Context) ([]*domain.Client, error)
	Delete(ctx context.Context, id string) error
}
