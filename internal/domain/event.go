package domain

import "github.com/google/uuid"

// LLMEvent is a response event produced by the LLM worker.
type LLMEvent struct {
	UserID uuid.UUID
	ChatID uuid.UUID
	Token  string
}
