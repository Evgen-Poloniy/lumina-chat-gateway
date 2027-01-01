// Package event forwards LLM events to the gateway transports.
package event

import (
	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/domain"
)

// Generate mocks of the event ports to test the package in isolation.
//go:generate go tool mockgen -source=event.go -destination=mocks/mock_event.go -package=mock_event

// Sender delivers LLM events to connected WebSocket clients.
type Sender interface {
	// Send delivers the event to the connected clients of the event's user.
	// It returns domain.ErrClientNotConnected when the user has no connections.
	Send(event domain.LLMEvent) error
}

// EventService forwards LLM events to the clients of their users.
type EventService struct {
	sender Sender
}

// NewEventService creates an event service that sends events with the given sender.
func NewEventService(sender Sender) *EventService {
	return &EventService{
		sender: sender,
	}
}
