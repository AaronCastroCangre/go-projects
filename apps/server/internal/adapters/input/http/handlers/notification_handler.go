package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jdiestra/websocket-notification-app/apps/server/internal/core/ports/input"
	"github.com/jdiestra/websocket-notification-app/apps/server/internal/infrastructure/logger"
	"github.com/jdiestra/websocket-notification-app/apps/server/pkg/apierror"
)

type NotificationHandler struct {
	service input.NotificationService
	logger  *logger.Logger
}

type NotificationResponse struct {
	Data interface{} `json:"data"`
}

type NotificationsResponse struct {
	Data  interface{} `json:"data"`
	Count int         `json:"count"`
}

func NewNotificationHandler(service input.NotificationService, log *logger.Logger) *NotificationHandler {
	return &NotificationHandler{
		service: service,
		logger:  log.WithComponent("notification_handler"),
	}
}

func (h *NotificationHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req input.CreateNotificationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Warn().Err(err).Msg("failed to decode request body")
		apierror.WriteError(w, apierror.ErrBadRequest)
		return
	}

	notification, err := h.service.Create(r.Context(), req)
	if err != nil {
		apiErr := apierror.FromError(err)
		apierror.WriteError(w, apiErr)
		return
	}

	apierror.WriteJSON(w, http.StatusCreated, NotificationResponse{Data: notification})
}

func (h *NotificationHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		apierror.WriteError(w, apierror.ErrBadRequest)
		return
	}

	notification, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		apiErr := apierror.FromError(err)
		apierror.WriteError(w, apiErr)
		return
	}

	apierror.WriteJSON(w, http.StatusOK, NotificationResponse{Data: notification})
}

func (h *NotificationHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")

	var notifications interface{}
	var err error

	if userID != "" {
		notifications, err = h.service.GetByUserID(r.Context(), userID)
	} else {
		notifications, err = h.service.GetAll(r.Context())
	}

	if err != nil {
		apiErr := apierror.FromError(err)
		apierror.WriteError(w, apiErr)
		return
	}

	// Get count
	var count int
	if notifs, ok := notifications.([]*interface{}); ok {
		count = len(notifs)
	} else {
		// Use reflection or type assertion
		count = getSliceLen(notifications)
	}

	apierror.WriteJSON(w, http.StatusOK, NotificationsResponse{Data: notifications, Count: count})
}

func (h *NotificationHandler) MarkAsRead(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		apierror.WriteError(w, apierror.ErrBadRequest)
		return
	}

	notification, err := h.service.MarkAsRead(r.Context(), id)
	if err != nil {
		apiErr := apierror.FromError(err)
		apierror.WriteError(w, apiErr)
		return
	}

	apierror.WriteJSON(w, http.StatusOK, NotificationResponse{Data: notification})
}

func (h *NotificationHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		apierror.WriteError(w, apierror.ErrBadRequest)
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		apiErr := apierror.FromError(err)
		apierror.WriteError(w, apiErr)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func getSliceLen(v interface{}) int {
	switch s := v.(type) {
	case []interface{}:
		return len(s)
	default:
		// Use reflection as fallback
		return 0
	}
}
