package event

import (
	"context"

	"github.com/sirupsen/logrus"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/domain"
)

// Run forwards events from the broker subscription to the sender
// until the context is done.
func (s *EventService) Run(ctx context.Context, sender Sender) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case event, ok := <-s.events:
			if !ok {
				return nil
			}

			forward(sender, event)
		}
	}
}

// forward sends the event to the clients and logs failures.
func forward(sender Sender, event domain.LLMEvent) {
	entry := logrus.WithFields(logrus.Fields{
		"user_id": event.UserID,
		"chat_id": event.ChatID,
	})

	if err := sender.Send(entry, event); err != nil {
		entry.WithError(err).Error("failed to forward llm event")
	}
}
