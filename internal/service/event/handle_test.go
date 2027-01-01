package event_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/domain"
	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/service/event"
	mock_event "github.com/Evgen-Poloniy/lumina-chat-gateway/internal/service/event/mocks"
)

func TestHandleEvent(t *testing.T) {
	t.Parallel()

	sendErr := errors.New("send failed")

	tests := []struct {
		name    string
		sendErr error
		wantErr bool
	}{
		{
			name: "delivered",
		},
		{
			name:    "offline user",
			sendErr: domain.ErrClientNotConnected,
		},
		{
			name:    "send failure",
			sendErr: sendErr,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			sender := mock_event.NewMockSender(ctrl)

			llmEvent := domain.LLMEvent{
				UserID: uuid.New(),
				ChatID: uuid.New(),
				Token:  "token",
			}

			sender.EXPECT().Send(llmEvent).Return(tt.sendErr)

			service := event.NewEventService(sender)

			err := service.HandleEvent(llmEvent)
			if (err != nil) != tt.wantErr {
				t.Fatalf("HandleEvent() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr && !errors.Is(err, sendErr) {
				t.Errorf("HandleEvent() error = %v, want wrapped %v", err, sendErr)
			}
		})
	}
}
