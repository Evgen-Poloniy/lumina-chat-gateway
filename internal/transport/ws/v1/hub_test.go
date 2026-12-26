package v1

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/sirupsen/logrus"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/domain"
)

// testEntry returns a logger entry that discards its output.
func testEntry(t *testing.T) *logrus.Entry {
	t.Helper()

	logger := logrus.New()
	logger.SetOutput(io.Discard)

	return logger.WithField("test", t.Name())
}

// newTestConn opens a real WebSocket connection and returns the server side.
func newTestConn(t *testing.T) *websocket.Conn {
	t.Helper()

	conns := make(chan *websocket.Conn, 1)

	upgrader := websocket.Upgrader{}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}

		conns <- conn
	}))

	t.Cleanup(server.Close)

	url := "ws" + strings.TrimPrefix(server.URL, "http")

	clientConn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("dial websocket: %v", err)
	}

	t.Cleanup(func() {
		_ = clientConn.Close()
	})

	select {
	case conn := <-conns:
		return conn
	case <-time.After(time.Second):
		t.Fatal("expected server connection")

		return nil
	}
}

// receiveEvent reads the next queued payload of the client.
func receiveEvent(t *testing.T, c *client) eventMessage {
	t.Helper()

	select {
	case payload := <-c.send:
		var message eventMessage
		if err := json.Unmarshal(payload, &message); err != nil {
			t.Fatalf("decode event: %v", err)
		}

		return message
	case <-time.After(time.Second):
		t.Fatal("expected event in the send queue")

		return eventMessage{}
	}
}

func TestHubSendToAllUserConnections(t *testing.T) {
	t.Parallel()

	hub := NewHub()

	defer hub.Close()

	userID := uuid.New()
	chatID := uuid.New()

	first := hub.Add(userID, newTestConn(t))
	second := hub.Add(userID, newTestConn(t))

	event := domain.LLMEvent{UserID: userID, ChatID: chatID, Token: "token"}

	if err := hub.Send(testEntry(t), event); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, c := range []*client{first, second} {
		message := receiveEvent(t, c)

		if message.ChatID != chatID || message.Token != "token" {
			t.Errorf("event = %+v, want chat %s and token %q", message, chatID, "token")
		}
	}
}

func TestHubRemoveKeepsOtherConnections(t *testing.T) {
	t.Parallel()

	hub := NewHub()

	defer hub.Close()

	userID := uuid.New()

	first := hub.Add(userID, newTestConn(t))
	second := hub.Add(userID, newTestConn(t))

	hub.Remove(userID, first)

	if first.ctx.Err() == nil {
		t.Error("removed client is not stopped")
	}

	if err := hub.Send(testEntry(t), domain.LLMEvent{UserID: userID, Token: "token"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if message := receiveEvent(t, second); message.Token != "token" {
		t.Errorf("token = %q, want %q", message.Token, "token")
	}
}

func TestHubSendNotConnected(t *testing.T) {
	t.Parallel()

	hub := NewHub()

	defer hub.Close()

	if err := hub.Send(testEntry(t), domain.LLMEvent{UserID: uuid.New()}); err != domain.ErrClientNotConnected {
		t.Errorf("error = %v, want %v", err, domain.ErrClientNotConnected)
	}
}

func TestHubSendDisconnectsSlowClient(t *testing.T) {
	t.Parallel()

	hub := NewHub()

	defer hub.Close()

	userID := uuid.New()
	c := hub.Add(userID, newTestConn(t))

	for range sendQueueSize {
		c.send <- []byte{}
	}

	if err := hub.Send(testEntry(t), domain.LLMEvent{UserID: userID}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if c.ctx.Err() == nil {
		t.Error("slow client is not stopped")
	}

	if err := hub.Send(testEntry(t), domain.LLMEvent{UserID: userID}); err != domain.ErrClientNotConnected {
		t.Errorf("error = %v, want %v", err, domain.ErrClientNotConnected)
	}
}

// TestHubSendRemovesStoppedClient verifies that a client with a cancelled context
// is dropped from the hub, while active connections still receive the event.
func TestHubSendRemovesStoppedClient(t *testing.T) {
	t.Parallel()

	hub := NewHub()

	defer hub.Close()

	userID := uuid.New()

	stopped := hub.Add(userID, newTestConn(t))
	active := hub.Add(userID, newTestConn(t))

	// A full queue makes the cancelled context the only ready send branch.
	for range sendQueueSize {
		stopped.send <- []byte{}
	}

	stopped.stop()

	if err := hub.Send(testEntry(t), domain.LLMEvent{UserID: userID, Token: "token"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if message := receiveEvent(t, active); message.Token != "token" {
		t.Errorf("token = %q, want %q", message.Token, "token")
	}

	hub.mu.RLock()
	remaining := append([]*client(nil), hub.clients[userID]...)
	hub.mu.RUnlock()

	if len(remaining) != 1 || remaining[0] != active {
		t.Errorf("hub keeps %d clients, want only the active one", len(remaining))
	}
}

func TestHubClose(t *testing.T) {
	t.Parallel()

	hub := NewHub()

	userID := uuid.New()

	first := hub.Add(userID, newTestConn(t))
	second := hub.Add(userID, newTestConn(t))

	hub.Close()

	for _, c := range []*client{first, second} {
		if c.ctx.Err() == nil {
			t.Error("client is not stopped after close")
		}
	}

	hub.mu.RLock()
	count := len(hub.clients)
	hub.mu.RUnlock()

	if count != 0 {
		t.Errorf("hub keeps %d users after close, want 0", count)
	}
}
