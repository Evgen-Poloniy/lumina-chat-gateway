package domain

// AppError represents error type with upper case error code,
// users message and logging internal error.
type AppError struct {
	Code    string
	Message string
	Err     error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Message
	}

	return e.Err.Error()
}

func (e *AppError) Unwrap() error {
	return e.Err
}
