package event

import (
	"errors"
	"fmt"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/domain"
)

// HandleEvent sends the event to the clients of its user.
// An offline user is a normal case: the event is dropped and no error is returned.
func (s *EventService) HandleEvent(event domain.LLMEvent) error {
	if err := s.sender.Send(event); err != nil {
		if errors.Is(err, domain.ErrClientNotConnected) {
			return nil
		}

		return fmt.Errorf("send llm event: %w", err)
	}

	return nil
}
