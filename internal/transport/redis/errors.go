package redis

import "errors"

// Event decoding and subscription errors.
var (
	// ErrMissingEventUserID indicates that the event has no user_id.
	ErrMissingEventUserID = errors.New("user_id is missing")
	// ErrMissingEventChatID indicates that the event has no chat_id.
	ErrMissingEventChatID = errors.New("chat_id is missing")
	// ErrSubscriptionClosed indicates that the Redis subscription channel is closed.
	ErrSubscriptionClosed = errors.New("redis subscription channel closed")
)
