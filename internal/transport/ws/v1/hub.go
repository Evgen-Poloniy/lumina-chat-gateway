package v1

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/sirupsen/logrus"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/domain"
)

// sendQueueSize is the buffer size of the per-client send queue.
const sendQueueSize = 64

// eventMessage is an LLM event sent to a WebSocket client.
type eventMessage struct {
	UserID uuid.UUID `json:"user_id"`
	ChatID uuid.UUID `json:"chat_id"`
	Token  string    `json:"token"`
}

// client is a WebSocket connection with its own write lock and send queue.
type client struct {
	mu   sync.Mutex
	conn *websocket.Conn
	send chan []byte

	ctx    context.Context
	cancel context.CancelFunc
}

// stop signals the writer goroutine to exit and closes the connection.
// It is safe to call multiple times: cancel is idempotent and Close is ignored.
func (c *client) stop() {
	c.cancel()
	_ = c.conn.Close()
}

// Hub keeps every active WebSocket client per user ID.
// It is safe for concurrent use.
type Hub struct {
	mu      sync.RWMutex
	clients map[uuid.UUID][]*client
}

// NewHub creates an empty client hub.
func NewHub() *Hub {
	return &Hub{
		clients: make(map[uuid.UUID][]*client),
	}
}

// Add stores the connection by user ID and returns its client.
// A user may have several active connections; every one of them receives events.
func (h *Hub) Add(userID uuid.UUID, conn *websocket.Conn) *client {
	ctx, cancel := context.WithCancel(context.Background())

	client := &client{
		conn:   conn,
		send:   make(chan []byte, sendQueueSize),
		ctx:    ctx,
		cancel: cancel,
	}

	h.mu.Lock()
	h.clients[userID] = append(h.clients[userID], client)
	h.mu.Unlock()

	return client
}

// Remove deletes the client from the user's connections and stops it.
func (h *Hub) Remove(userID uuid.UUID, c *client) {
	h.mu.Lock()

	clients := h.clients[userID]
	remaining := make([]*client, 0, len(clients))

	for _, client := range clients {
		if client != c {
			remaining = append(remaining, client)
		}
	}

	if len(remaining) == 0 {
		delete(h.clients, userID)
	} else {
		h.clients[userID] = remaining
	}

	h.mu.Unlock()

	c.stop()
}

// Close closes all active client connections.
func (h *Hub) Close() {
	h.mu.Lock()

	clients := make([]*client, 0, len(h.clients))
	for userID, userClients := range h.clients {
		clients = append(clients, userClients...)

		delete(h.clients, userID)
	}

	h.mu.Unlock()

	for _, c := range clients {
		c.stop()
	}
}

// Send queues the event for every active connection of the event's user.
// It returns domain.ErrClientNotConnected when the user is offline.
// A client that does not keep up with the event stream is disconnected so that
// it can reconnect with an empty queue; the disconnection is reported to the entry.
func (h *Hub) Send(entry *logrus.Entry, event domain.LLMEvent) error {
	h.mu.RLock()
	clients := append([]*client(nil), h.clients[event.UserID]...)
	h.mu.RUnlock()

	if len(clients) == 0 {
		return domain.ErrClientNotConnected
	}

	payload, err := json.Marshal(eventMessage{
		UserID: event.UserID,
		ChatID: event.ChatID,
		Token:  event.Token,
	})
	if err != nil {
		return fmt.Errorf("encode websocket event: %w", err)
	}

	for _, c := range clients {
		select {
		case <-c.ctx.Done():
			h.Remove(event.UserID, c)
		case c.send <- payload:
		default:
			h.Remove(event.UserID, c)
			entry.Info("disconnecting slow websocket client")
		}
	}

	return nil
}
