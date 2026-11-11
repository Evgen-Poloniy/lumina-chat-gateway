package domain

import "errors"

// ErrChatNotFound indicates that the requested chat does not exist.
var ErrChatNotFound = errors.New("chat not found")

// AppError represents an application error with a machine-readable code,
// a user-facing message, and the underlying error for logging.
type AppError struct {
	Code    string
	Message string
	Err     error
}

// Error implements the error interface.
func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Message
	}

	return e.Err.Error()
}

// Unwrap returns the underlying error.
func (e *AppError) Unwrap() error {
	return e.Err
}

// NewAppError creates an application error.
func NewAppError(code, message string, err error) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}
