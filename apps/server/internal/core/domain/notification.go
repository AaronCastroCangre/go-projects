package domain

import (
	"time"

	"github.com/google/uuid"
)

type NotificationType string

const (
	NotificationTypeInfo    NotificationType = "info"
	NotificationTypeWarning NotificationType = "warning"
	NotificationTypeError   NotificationType = "error"
	NotificationTypeSuccess NotificationType = "success"
)

type Notification struct {
	ID        string           `json:"id"`
	Title     string           `json:"title"`
	Body      string           `json:"body"`
	Type      NotificationType `json:"type"`
	UserID    string           `json:"user_id"`
	Read      bool             `json:"read"`
	CreatedAt time.Time        `json:"created_at"`
	UpdatedAt time.Time        `json:"updated_at"`
}

func NewNotification(title, body string, notifType NotificationType, userID string) *Notification {
	now := time.Now().UTC()
	return &Notification{
		ID:        uuid.New().String(),
		Title:     title,
		Body:      body,
		Type:      notifType,
		UserID:    userID,
		Read:      false,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func (n *Notification) MarkAsRead() {
	n.Read = true
	n.UpdatedAt = time.Now().UTC()
}

func (n *Notification) IsValid() bool {
	return n.Title != "" && n.Body != "" && n.UserID != ""
}

func IsValidNotificationType(t string) bool {
	switch NotificationType(t) {
	case NotificationTypeInfo, NotificationTypeWarning, NotificationTypeError, NotificationTypeSuccess:
		return true
	}
	return false
}
