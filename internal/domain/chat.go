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
	Effort    string
	CreatedAt time.Time
}

// CreateChat contains the data required to create a chat.
type CreateChat struct {
	ID     uuid.UUID
	UserID uuid.UUID
	Name   string
	Prompt string
	Model  string
	Effort string
}

// UpdateChat contains the fields of a chat that can be updated.
type UpdateChat struct {
	ID     uuid.UUID
	UserID uuid.UUID
	Name   string
	Model  string
	Effort string
}

// Message represents a message of a chat.
type Message struct {
	ID        uuid.UUID
	ChatID    uuid.UUID
	Content   string
	Model     string
	Effort    string
	Status    string
	CreatedAt time.Time
}

// MaxPageLimit is the maximum allowed page size.
const MaxPageLimit = 100

// GetMessages contains the parameters for getting chat messages.
type GetMessages struct {
	UserID uuid.UUID
	ChatID uuid.UUID
	Limit  int
	Page   int
}

// GetChats contains the parameters for getting a user's chats.
type GetChats struct {
	UserID uuid.UUID
	Limit  int
	Page   int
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
