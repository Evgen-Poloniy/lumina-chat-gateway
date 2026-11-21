package domain

import "errors"

// ErrChatNotFound indicates that the requested chat does not exist.
var ErrChatNotFound = errors.New("chat not found")

// LLM event errors.
var (
	// ErrMissingEventUserID indicates that the event has no user_id.
	ErrMissingEventUserID = errors.New("user_id is missing")
	// ErrMissingEventChatID indicates that the event has no chat_id.
	ErrMissingEventChatID = errors.New("chat_id is missing")
	// ErrRedisSubscriptionClosed indicates that the Redis subscription channel is closed.
	ErrRedisSubscriptionClosed = errors.New("redis subscription channel closed")
	// ErrClientNotConnected indicates that the user has no active WebSocket connection.
	ErrClientNotConnected = errors.New("client is not connected")
	// ErrClientDisconnected indicates that the client did not keep up with
	// the event stream and was disconnected.
	ErrClientDisconnected = errors.New("client disconnected")
)

// Authentication errors.
var (
	// ErrMissingAuthorizationHeader indicates that the Authorization header is absent.
	ErrMissingAuthorizationHeader = errors.New("authorization header is missing")
	// ErrInvalidAuthorizationScheme indicates that the authorization scheme is not Bearer.
	ErrInvalidAuthorizationScheme = errors.New("authorization header must use the Bearer scheme")
	// ErrMissingAccessToken indicates that the access token is missing.
	ErrMissingAccessToken = errors.New("access token is missing")
	// ErrMissingAccessTokenSubject indicates that the access token has no subject claim.
	ErrMissingAccessTokenSubject = errors.New("access token subject is missing")
	// ErrInvalidAccessTokenSubject indicates that the access token subject is not a valid UUID.
	ErrInvalidAccessTokenSubject = errors.New("access token subject is not a valid UUID")
	// ErrMissingAccessTokenRoles indicates that the access token has no roles claim.
	ErrMissingAccessTokenRoles = errors.New("access token roles are missing")
)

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
