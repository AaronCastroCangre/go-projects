package memory

import (
	"context"
	"testing"

	"github.com/jdiestra/websocket-notification-app/apps/server/internal/core/domain"
	"github.com/stretchr/testify/assert"
)

func TestNotificationRepository_Save(t *testing.T) {
	tests := []struct {
		name         string
		notification *domain.Notification
		setup        func(*notificationRepository)
		wantErr      bool
		expectedErr  error
	}{
		{
			name:         "successful save",
			notification: domain.NewNotification("Test", "Body", domain.NotificationTypeInfo, "user123"),
			setup:        func(r *notificationRepository) {},
			wantErr:      false,
		},
		{
			name: "duplicate notification",
			notification: &domain.Notification{
				ID:     "existing-id",
				Title:  "Test",
				Body:   "Body",
				UserID: "user123",
			},
			setup: func(r *notificationRepository) {
				r.notifications["existing-id"] = &domain.Notification{ID: "existing-id"}
			},
			wantErr:     true,
			expectedErr: domain.ErrDuplicateNotification,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &notificationRepository{
				notifications: make(map[string]*domain.Notification),
			}
			tt.setup(repo)

			err := repo.Save(context.Background(), tt.notification)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedErr, err)
			} else {
				assert.NoError(t, err)
				assert.Contains(t, repo.notifications, tt.notification.ID)
			}
		})
	}
}

func TestNotificationRepository_FindByID(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		setup   func(*notificationRepository)
		wantErr bool
	}{
		{
			name: "notification found",
			id:   "notif-123",
			setup: func(r *notificationRepository) {
				r.notifications["notif-123"] = &domain.Notification{
					ID:     "notif-123",
					Title:  "Test",
					UserID: "user123",
				}
			},
			wantErr: false,
		},
		{
			name:    "notification not found",
			id:      "nonexistent",
			setup:   func(r *notificationRepository) {},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &notificationRepository{
				notifications: make(map[string]*domain.Notification),
			}
			tt.setup(repo)

			notification, err := repo.FindByID(context.Background(), tt.id)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, notification)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, notification)
				assert.Equal(t, tt.id, notification.ID)
			}
		})
	}
}

func TestNotificationRepository_FindByUserID(t *testing.T) {
	tests := []struct {
		name          string
		userID        string
		setup         func(*notificationRepository)
		expectedCount int
	}{
		{
			name:   "notifications found",
			userID: "user123",
			setup: func(r *notificationRepository) {
				r.notifications["notif-1"] = &domain.Notification{ID: "notif-1", UserID: "user123"}
				r.notifications["notif-2"] = &domain.Notification{ID: "notif-2", UserID: "user123"}
				r.notifications["notif-3"] = &domain.Notification{ID: "notif-3", UserID: "user456"}
			},
			expectedCount: 2,
		},
		{
			name:   "no notifications for user",
			userID: "user999",
			setup: func(r *notificationRepository) {
				r.notifications["notif-1"] = &domain.Notification{ID: "notif-1", UserID: "user123"}
			},
			expectedCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &notificationRepository{
				notifications: make(map[string]*domain.Notification),
			}
			tt.setup(repo)

			notifications, err := repo.FindByUserID(context.Background(), tt.userID)

			assert.NoError(t, err)
			assert.Len(t, notifications, tt.expectedCount)
		})
	}
}

func TestNotificationRepository_FindAll(t *testing.T) {
	tests := []struct {
		name          string
		setup         func(*notificationRepository)
		expectedCount int
	}{
		{
			name: "multiple notifications",
			setup: func(r *notificationRepository) {
				r.notifications["notif-1"] = &domain.Notification{ID: "notif-1"}
				r.notifications["notif-2"] = &domain.Notification{ID: "notif-2"}
				r.notifications["notif-3"] = &domain.Notification{ID: "notif-3"}
			},
			expectedCount: 3,
		},
		{
			name:          "empty repository",
			setup:         func(r *notificationRepository) {},
			expectedCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &notificationRepository{
				notifications: make(map[string]*domain.Notification),
			}
			tt.setup(repo)

			notifications, err := repo.FindAll(context.Background())

			assert.NoError(t, err)
			assert.Len(t, notifications, tt.expectedCount)
		})
	}
}

func TestNotificationRepository_Update(t *testing.T) {
	tests := []struct {
		name         string
		notification *domain.Notification
		setup        func(*notificationRepository)
		wantErr      bool
	}{
		{
			name: "successful update",
			notification: &domain.Notification{
				ID:    "notif-123",
				Title: "Updated Title",
				Read:  true,
			},
			setup: func(r *notificationRepository) {
				r.notifications["notif-123"] = &domain.Notification{
					ID:    "notif-123",
					Title: "Original Title",
					Read:  false,
				}
			},
			wantErr: false,
		},
		{
			name: "notification not found",
			notification: &domain.Notification{
				ID: "nonexistent",
			},
			setup:   func(r *notificationRepository) {},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &notificationRepository{
				notifications: make(map[string]*domain.Notification),
			}
			tt.setup(repo)

			err := repo.Update(context.Background(), tt.notification)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.notification.Title, repo.notifications[tt.notification.ID].Title)
			}
		})
	}
}

func TestNotificationRepository_Delete(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		setup   func(*notificationRepository)
		wantErr bool
	}{
		{
			name: "successful delete",
			id:   "notif-123",
			setup: func(r *notificationRepository) {
				r.notifications["notif-123"] = &domain.Notification{ID: "notif-123"}
			},
			wantErr: false,
		},
		{
			name:    "notification not found",
			id:      "nonexistent",
			setup:   func(r *notificationRepository) {},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &notificationRepository{
				notifications: make(map[string]*domain.Notification),
			}
			tt.setup(repo)

			err := repo.Delete(context.Background(), tt.id)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.NotContains(t, repo.notifications, tt.id)
			}
		})
	}
}
