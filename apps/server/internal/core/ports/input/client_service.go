package input

import (
	"context"

	"github.com/jdiestra/websocket-notification-app/apps/server/internal/core/domain"
)

type ClientService interface {
	Register(ctx context.Context, userID string) (*domain.Client, error)
	Unregister(ctx context.Context, clientID string) error
	GetByID(ctx context.Context, clientID string) (*domain.Client, error)
	GetByUserID(ctx context.Context, userID string) ([]*domain.Client, error)
	GetAll(ctx context.Context) ([]*domain.Client, error)
}
