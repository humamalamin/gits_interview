package domain

import "errors"

// AppError represents a custom error type in the application.
type AppError struct {
	Type    ErrorType
	Message string
	Err     error
}

type ErrorType string

const (
	ErrNotFound      ErrorType = "NOT_FOUND"
	ErrConflict      ErrorType = "CONFLICT"
	ErrValidation    ErrorType = "VALIDATION_FAILED"
	ErrUnauthorized  ErrorType = "UNAUTHORIZED"
	ErrInternal      ErrorType = "INTERNAL_ERROR"
	ErrInvalidID     ErrorType = "INVALID_ID"
)

func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

func NewAppError(errType ErrorType, message string, err error) *AppError {
	return &AppError{
		Type:    errType,
		Message: message,
		Err:     err,
	}
}

// Ensure error implements the standard error interface
var _ error = (*AppError)(nil)

// IsAppError checks if an error is of type *AppError
func IsAppError(err error) (*AppError, bool) {
	var appErr *AppError
	ok := errors.As(err, &appErr)
	return appErr, ok
}
