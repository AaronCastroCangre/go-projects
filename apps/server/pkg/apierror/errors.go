package apierror

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/jdiestra/websocket-notification-app/apps/server/internal/core/domain"
	"github.com/jdiestra/websocket-notification-app/apps/server/internal/infrastructure/validator"
)

type APIError struct {
	Code       string            `json:"code"`
	Message    string            `json:"message"`
	Details    []ValidationError `json:"details,omitempty"`
	StatusCode int               `json:"-"`
}

type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ErrorResponse struct {
	Error APIError `json:"error"`
}

func (e *APIError) Error() string {
	return e.Message
}

func NewAPIError(code, message string, statusCode int) *APIError {
	return &APIError{
		Code:       code,
		Message:    message,
		StatusCode: statusCode,
	}
}

func NewValidationError(details []ValidationError) *APIError {
	return &APIError{
		Code:       "VALIDATION_ERROR",
		Message:    "Request validation failed",
		Details:    details,
		StatusCode: http.StatusBadRequest,
	}
}

var (
	ErrNotFound = &APIError{
		Code:       "NOT_FOUND",
		Message:    "Resource not found",
		StatusCode: http.StatusNotFound,
	}

	ErrBadRequest = &APIError{
		Code:       "BAD_REQUEST",
		Message:    "Invalid request",
		StatusCode: http.StatusBadRequest,
	}

	ErrInternalServer = &APIError{
		Code:       "INTERNAL_ERROR",
		Message:    "Internal server error",
		StatusCode: http.StatusInternalServerError,
	}

	ErrUnauthorized = &APIError{
		Code:       "UNAUTHORIZED",
		Message:    "Unauthorized access",
		StatusCode: http.StatusUnauthorized,
	}
)

func FromError(err error) *APIError {
	if err == nil {
		return nil
	}

	// Check for domain errors
	if errors.Is(err, domain.ErrNotificationNotFound) || errors.Is(err, domain.ErrClientNotFound) {
		return &APIError{
			Code:       "NOT_FOUND",
			Message:    err.Error(),
			StatusCode: http.StatusNotFound,
		}
	}

	if errors.Is(err, domain.ErrInvalidNotification) || errors.Is(err, domain.ErrInvalidClient) {
		return &APIError{
			Code:       "BAD_REQUEST",
			Message:    err.Error(),
			StatusCode: http.StatusBadRequest,
		}
	}

	if errors.Is(err, domain.ErrDuplicateNotification) || errors.Is(err, domain.ErrDuplicateClient) {
		return &APIError{
			Code:       "CONFLICT",
			Message:    err.Error(),
			StatusCode: http.StatusConflict,
		}
	}

	// Check for validation errors
	var validationErrs validator.ValidationErrors
	if errors.As(err, &validationErrs) {
		details := make([]ValidationError, len(validationErrs))
		for i, ve := range validationErrs {
			details[i] = ValidationError{
				Field:   ve.Field,
				Message: ve.Message,
			}
		}
		return NewValidationError(details)
	}

	// Check for domain error
	var domainErr *domain.DomainError
	if errors.As(err, &domainErr) {
		return &APIError{
			Code:       domainErr.Code,
			Message:    domainErr.Message,
			StatusCode: http.StatusBadRequest,
		}
	}

	// Default to internal server error
	return ErrInternalServer
}

func WriteError(w http.ResponseWriter, err *APIError) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(err.StatusCode)
	json.NewEncoder(w).Encode(ErrorResponse{Error: *err})
}

func WriteJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}
