package domain

import "github.com/google/uuid"

// Effort levels of a prompt. The LLM worker maps them to concrete model parameters.
const (
	EffortLow    = "low"
	EffortMedium = "medium"
	EffortHigh   = "high"

	// DefaultEffort is used when the client does not set an effort.
	DefaultEffort = EffortMedium
)

// PromptMessage contains the data required to send a message to the LLM.
type PromptMessage struct {
	UserID uuid.UUID
	ChatID uuid.UUID
	Prompt string
	Model  string
	Effort string
}
