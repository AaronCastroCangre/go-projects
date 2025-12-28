package http

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/jdiestra/websocket-notification-app/apps/server/internal/infrastructure/config"
	"github.com/jdiestra/websocket-notification-app/apps/server/internal/infrastructure/logger"
)

type Server struct {
	server *http.Server
	logger *logger.Logger
}

func NewServer(router *Router, cfg config.ServerConfig, log *logger.Logger) *Server {
	addr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)

	server := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	}

	return &Server{
		server: server,
		logger: log.WithComponent("http_server"),
	}
}

func (s *Server) Start() error {
	s.logger.Info().
		Str("addr", s.server.Addr).
		Msg("starting HTTP server")

	if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Info().Msg("shutting down HTTP server")

	shutdownCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	return s.server.Shutdown(shutdownCtx)
}

func (s *Server) Addr() string {
	return s.server.Addr
}
