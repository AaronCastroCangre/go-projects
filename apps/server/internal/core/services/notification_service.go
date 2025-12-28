package services

import (
	"context"

	"github.com/jdiestra/websocket-notification-app/apps/server/internal/core/domain"
	"github.com/jdiestra/websocket-notification-app/apps/server/internal/core/ports/input"
	"github.com/jdiestra/websocket-notification-app/apps/server/internal/core/ports/output"
	"github.com/jdiestra/websocket-notification-app/apps/server/internal/infrastructure/logger"
	"github.com/jdiestra/websocket-notification-app/apps/server/internal/infrastructure/validator"
)

type notificationService struct {
	repo        output.NotificationRepository
	broadcaster output.Broadcaster
	validator   *validator.Validator
	logger      *logger.Logger
}

func NewNotificationService(
	repo output.NotificationRepository,
	broadcaster output.Broadcaster,
	validator *validator.Validator,
	logger *logger.Logger,
) input.NotificationService {
	return &notificationService{
		repo:        repo,
		broadcaster: broadcaster,
		validator:   validator,
		logger:      logger.WithComponent("notification_service"),
	}
}

func (s *notificationService) Create(ctx context.Context, req input.CreateNotificationRequest) (*domain.Notification, error) {
	if err := s.validator.Validate(req); err != nil {
		s.logger.Warn().Err(err).Msg("validation failed for notification creation")
		return nil, err
	}

	notification := domain.NewNotification(
		req.Title,
		req.Body,
		domain.NotificationType(req.Type),
		req.UserID,
	)

	if err := s.repo.Save(ctx, notification); err != nil {
		s.logger.Error().Err(err).Msg("failed to save notification")
		return nil, err
	}

	s.logger.Info().
		Str("notification_id", notification.ID).
		Str("user_id", notification.UserID).
		Msg("notification created")

	// Broadcast to user
	if s.broadcaster != nil {
		if err := s.broadcaster.BroadcastToUser(notification.UserID, notification); err != nil {
			s.logger.Warn().Err(err).Msg("failed to broadcast notification")
		}
	}

	return notification, nil
}

func (s *notificationService) GetByID(ctx context.Context, id string) (*domain.Notification, error) {
	notification, err := s.repo.FindByID(ctx, id)
	if err != nil {
		s.logger.Warn().Err(err).Str("notification_id", id).Msg("notification not found")
		return nil, err
	}
	return notification, nil
}

func (s *notificationService) GetByUserID(ctx context.Context, userID string) ([]*domain.Notification, error) {
	notifications, err := s.repo.FindByUserID(ctx, userID)
	if err != nil {
		s.logger.Error().Err(err).Str("user_id", userID).Msg("failed to get notifications by user")
		return nil, err
	}
	return notifications, nil
}

func (s *notificationService) GetAll(ctx context.Context) ([]*domain.Notification, error) {
	notifications, err := s.repo.FindAll(ctx)
	if err != nil {
		s.logger.Error().Err(err).Msg("failed to get all notifications")
		return nil, err
	}
	return notifications, nil
}

func (s *notificationService) MarkAsRead(ctx context.Context, id string) (*domain.Notification, error) {
	notification, err := s.repo.FindByID(ctx, id)
	if err != nil {
		s.logger.Warn().Err(err).Str("notification_id", id).Msg("notification not found for mark as read")
		return nil, err
	}

	notification.MarkAsRead()

	if err := s.repo.Update(ctx, notification); err != nil {
		s.logger.Error().Err(err).Str("notification_id", id).Msg("failed to update notification")
		return nil, err
	}

	s.logger.Info().Str("notification_id", id).Msg("notification marked as read")
	return notification, nil
}

func (s *notificationService) Delete(ctx context.Context, id string) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		s.logger.Warn().Err(err).Str("notification_id", id).Msg("failed to delete notification")
		return err
	}

	s.logger.Info().Str("notification_id", id).Msg("notification deleted")
	return nil
}
