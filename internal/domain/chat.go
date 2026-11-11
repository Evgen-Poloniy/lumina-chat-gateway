package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

// Chat represents a chat with the LLM.
type Chat struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Name      string
	Model     string
	CreatedAt time.Time
}

// CreateChat contains the data required to create a chat.
type CreateChat struct {
	ID     uuid.UUID
	UserID uuid.UUID
	Name   string
	Model  string
	Prompt string
}

// UpdateChat contains the fields of a chat that can be updated.
type UpdateChat struct {
	ID    uuid.UUID
	Name  string
	Model string
}

// MakeChatName returns a chat name from the prompt limited to maxLength runes.
func MakeChatName(prompt string, maxLength int) string {
	runes := []rune(strings.TrimSpace(prompt))
	if maxLength <= 0 {
		return ""
	}

	if len(runes) <= maxLength {
		return string(runes)
	}

	return string(runes[:maxLength])
}
