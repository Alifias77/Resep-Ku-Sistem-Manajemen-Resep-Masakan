package service

import (
	"fmt"
	"net/http"
)

// AppError represents a domain or validation error mapped to an HTTP status code.
type AppError struct {
	StatusCode int
	Message    string
	Errors     []string
	Err        error
}

// Error implements the error interface.
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

// Unwrap returns the wrapped underlying error, if any.
func (e *AppError) Unwrap() error {
	return e.Err
}

// ValidationError constructs a 400 Bad Request error with field-level messages.
func ValidationError(details ...string) *AppError {
	return &AppError{
		StatusCode: http.StatusBadRequest,
		Message:    "validation error",
		Errors:     details,
	}
}

// UnauthorizedError constructs a 401 Unauthorized error.
func UnauthorizedError(message string) *AppError {
	return &AppError{
		StatusCode: http.StatusUnauthorized,
		Message:    message,
	}
}

// ForbiddenError constructs a 403 Forbidden error.
func ForbiddenError(message string) *AppError {
	return &AppError{
		StatusCode: http.StatusForbidden,
		Message:    message,
	}
}

// NotFoundError constructs a 404 Not Found error.
func NotFoundError(message string) *AppError {
	return &AppError{
		StatusCode: http.StatusNotFound,
		Message:    message,
	}
}

// ConflictError constructs a 409 Conflict error.
func ConflictError(message string) *AppError {
	return &AppError{
		StatusCode: http.StatusConflict,
		Message:    message,
	}
}
