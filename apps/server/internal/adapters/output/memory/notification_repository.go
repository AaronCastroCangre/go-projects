package memory

import (
	"context"
	"sync"

	"github.com/jdiestra/websocket-notification-app/apps/server/internal/core/domain"
	"github.com/jdiestra/websocket-notification-app/apps/server/internal/core/ports/output"
)

type notificationRepository struct {
	mu            sync.RWMutex
	notifications map[string]*domain.Notification
}

func NewNotificationRepository() output.NotificationRepository {
	return &notificationRepository{
		notifications: make(map[string]*domain.Notification),
	}
}

func (r *notificationRepository) Save(ctx context.Context, notification *domain.Notification) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.notifications[notification.ID]; exists {
		return domain.ErrDuplicateNotification
	}

	r.notifications[notification.ID] = notification
	return nil
}

func (r *notificationRepository) FindByID(ctx context.Context, id string) (*domain.Notification, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	notification, exists := r.notifications[id]
	if !exists {
		return nil, domain.ErrNotificationNotFound
	}

	return notification, nil
}

func (r *notificationRepository) FindByUserID(ctx context.Context, userID string) ([]*domain.Notification, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []*domain.Notification
	for _, notification := range r.notifications {
		if notification.UserID == userID {
			result = append(result, notification)
		}
	}

	return result, nil
}

func (r *notificationRepository) FindAll(ctx context.Context) ([]*domain.Notification, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]*domain.Notification, 0, len(r.notifications))
	for _, notification := range r.notifications {
		result = append(result, notification)
	}

	return result, nil
}

func (r *notificationRepository) Update(ctx context.Context, notification *domain.Notification) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.notifications[notification.ID]; !exists {
		return domain.ErrNotificationNotFound
	}

	r.notifications[notification.ID] = notification
	return nil
}

func (r *notificationRepository) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.notifications[id]; !exists {
		return domain.ErrNotificationNotFound
	}

	delete(r.notifications, id)
	return nil
}
