// Package event provides LLM events from a message broker to the gateway transports.
package event

import (
	"context"

	"github.com/sirupsen/logrus"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/domain"
)

// Generate mocks of the event ports to test the package in isolation.
//go:generate go tool mockgen -source=event.go -destination=mocks/mock_event.go -package=mock_event

// Subscriber receives LLM events from a message broker.
type Subscriber interface {
	// Subscribe returns a channel of events.
	// The channel is closed when the context is cancelled.
	Subscribe(ctx context.Context) <-chan domain.LLMEvent
}

// Sender delivers LLM events to connected WebSocket clients.
type Sender interface {
	// Send delivers the event to the target clients.
	// The entry is used to report clients disconnected while sending.
	Send(entry *logrus.Entry, event domain.LLMEvent) error
}

// EventService provides LLM events from a single broker subscription.
type EventService struct {
	events <-chan domain.LLMEvent
}

// NewEventService creates an event service and subscribes to the broker once.
func NewEventService(ctx context.Context, subscriber Subscriber) *EventService {
	return &EventService{
		events: subscriber.Subscribe(ctx),
	}
}
