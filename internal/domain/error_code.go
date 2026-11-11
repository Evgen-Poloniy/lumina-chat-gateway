package domain

// Application error codes.
const (
	// InvalidRequestBody indicates a malformed or missing request body.
	InvalidRequestBody = "INVALID_REQUEST_BODY"

	// InternalError indicates an unexpected server-side error.
	InternalError = "INTERNAL_ERROR"

	// UnknownError indicates an error that is not an application error.
	UnknownError = "UNKNOWN_ERROR"
)
