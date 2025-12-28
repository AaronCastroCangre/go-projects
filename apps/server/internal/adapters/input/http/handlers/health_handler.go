package handlers

import (
	"net/http"
	"time"

	"github.com/jdiestra/websocket-notification-app/apps/server/pkg/apierror"
)

type HealthHandler struct {
	startTime time.Time
}

type HealthResponse struct {
	Status    string `json:"status"`
	Timestamp string `json:"timestamp"`
	Uptime    string `json:"uptime"`
}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{
		startTime: time.Now(),
	}
}

func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	response := HealthResponse{
		Status:    "healthy",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Uptime:    time.Since(h.startTime).String(),
	}

	apierror.WriteJSON(w, http.StatusOK, response)
}
