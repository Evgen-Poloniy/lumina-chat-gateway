package domain

import "github.com/google/uuid"

// PromptMessage contains the data required to send a message to the LLM.
type PromptMessage struct {
	UserID uuid.UUID
	ChatID uuid.UUID
	Prompt string
	Model  string
}
