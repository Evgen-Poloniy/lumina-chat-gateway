package domain

// Application error codes.
const (
	// Unauthorized indicates missing, malformed, or invalid authentication data.
	Unauthorized = "UNAUTHORIZED"
	// Forbidden indicates that the request is not allowed from the current origin.
	Forbidden = "FORBIDDEN"

	// InvalidRequestBody indicates a malformed or missing request body.
	InvalidRequestBody = "INVALID_REQUEST_BODY"
	// InvalidQueryParam indicates a malformed query parameter.
	InvalidQueryParam = "INVALID_QUERY_PARAM"

	// InvalidChatID indicates a malformed chat identifier.
	InvalidChatID = "INVALID_CHAT_ID"
	// ChatNotFound indicates that the requested chat does not exist.
	ChatNotFound = "CHAT_NOT_FOUND"
	// InternalError indicates an unexpected server-side error.
	InternalError = "INTERNAL_ERROR"
	// UnknownError indicates an error that is not an application error.
	UnknownError = "UNKNOWN_ERROR"
)
