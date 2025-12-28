package output

import (
	"github.com/jdiestra/websocket-notification-app/apps/server/internal/core/domain"
)

type Broadcaster interface {
	BroadcastToUser(userID string, notification *domain.Notification) error
	BroadcastToAll(notification *domain.Notification) error
}
