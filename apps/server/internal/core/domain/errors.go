package domain

import "errors"

var (
	ErrNotificationNotFound = errors.New("notification not found")
	ErrClientNotFound       = errors.New("client not found")
	ErrInvalidNotification  = errors.New("invalid notification data")
	ErrInvalidClient        = errors.New("invalid client data")
	ErrDuplicateNotification = errors.New("notification already exists")
	ErrDuplicateClient       = errors.New("client already exists")
)

type DomainError struct {
	Code    string
	Message string
	Err     error
}

func (e *DomainError) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

func (e *DomainError) Unwrap() error {
	return e.Err
}

func NewDomainError(code, message string, err error) *DomainError {
	return &DomainError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}
