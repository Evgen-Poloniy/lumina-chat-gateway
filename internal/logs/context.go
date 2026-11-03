package logs

import (
	"context"

	"github.com/sirupsen/logrus"
)

type requestIDKey struct{}

// WithRequestID returns a copy of ctx carrying the request ID.
func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDKey{}, requestID)
}

// RequestIDFromContext returns the request ID stored in ctx, if any.
func RequestIDFromContext(ctx context.Context) string {
	requestID, _ := ctx.Value(requestIDKey{}).(string)

	return requestID
}

// FromContext returns a logger entry carrying the request ID from ctx.
func FromContext(ctx context.Context) *logrus.Entry {
	requestID := RequestIDFromContext(ctx)
	if requestID == "" {
		return logrus.NewEntry(logrus.StandardLogger())
	}

	return logrus.WithField("id", requestID)
}
