package services

import (
	"context"

	"github.com/jdiestra/websocket-notification-app/apps/server/internal/core/domain"
	"github.com/jdiestra/websocket-notification-app/apps/server/internal/core/ports/input"
	"github.com/jdiestra/websocket-notification-app/apps/server/internal/core/ports/output"
	"github.com/jdiestra/websocket-notification-app/apps/server/internal/infrastructure/logger"
)

type clientService struct {
	repo   output.ClientRepository
	logger *logger.Logger
}

func NewClientService(
	repo output.ClientRepository,
	logger *logger.Logger,
) input.ClientService {
	return &clientService{
		repo:   repo,
		logger: logger.WithComponent("client_service"),
	}
}

func (s *clientService) Register(ctx context.Context, userID string) (*domain.Client, error) {
	if userID == "" {
		return nil, domain.ErrInvalidClient
	}

	client := domain.NewClient(userID)

	if err := s.repo.Save(ctx, client); err != nil {
		s.logger.Error().Err(err).Msg("failed to save client")
		return nil, err
	}

	s.logger.Info().
		Str("client_id", client.ID).
		Str("user_id", client.UserID).
		Msg("client registered")

	return client, nil
}

func (s *clientService) Unregister(ctx context.Context, clientID string) error {
	if err := s.repo.Delete(ctx, clientID); err != nil {
		s.logger.Warn().Err(err).Str("client_id", clientID).Msg("failed to unregister client")
		return err
	}

	s.logger.Info().Str("client_id", clientID).Msg("client unregistered")
	return nil
}

func (s *clientService) GetByID(ctx context.Context, clientID string) (*domain.Client, error) {
	client, err := s.repo.FindByID(ctx, clientID)
	if err != nil {
		s.logger.Warn().Err(err).Str("client_id", clientID).Msg("client not found")
		return nil, err
	}
	return client, nil
}

func (s *clientService) GetByUserID(ctx context.Context, userID string) ([]*domain.Client, error) {
	clients, err := s.repo.FindByUserID(ctx, userID)
	if err != nil {
		s.logger.Error().Err(err).Str("user_id", userID).Msg("failed to get clients by user")
		return nil, err
	}
	return clients, nil
}

func (s *clientService) GetAll(ctx context.Context) ([]*domain.Client, error) {
	clients, err := s.repo.FindAll(ctx)
	if err != nil {
		s.logger.Error().Err(err).Msg("failed to get all clients")
		return nil, err
	}
	return clients, nil
}
