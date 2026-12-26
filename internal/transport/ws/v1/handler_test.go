package v1

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/MicahParks/jwkset"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/config"
	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/domain"
)

// staticKeyfunc implements keyfunc.Keyfunc with a single public key.
type staticKeyfunc struct {
	publicKey *rsa.PublicKey
}

func (f staticKeyfunc) Keyfunc(*jwt.Token) (any, error) {
	return f.publicKey, nil
}

func (f staticKeyfunc) KeyfuncCtx(context.Context) jwt.Keyfunc {
	return f.Keyfunc
}

func (f staticKeyfunc) Storage() jwkset.Storage {
	return nil
}

func (f staticKeyfunc) VerificationKeySet(context.Context) (jwt.VerificationKeySet, error) {
	return jwt.VerificationKeySet{}, nil
}

// newToken creates an RS256 access token for the user.
func newToken(t *testing.T, key *rsa.PrivateKey, userID uuid.UUID, expiresAt time.Time) string {
	t.Helper()

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"sub": userID.String(),
		"exp": jwt.NewNumericDate(expiresAt),
	})

	raw, err := token.SignedString(key)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}

	return raw
}

// newTestWSServer starts an HTTP server with the WebSocket handler.
func newTestWSServer(t *testing.T, cfg *config.WSConfig) (*Hub, string, *rsa.PrivateKey) {
	t.Helper()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate RSA key: %v", err)
	}

	hub := NewHub()
	handler := NewHandler(
		hub,
		cfg,
		&config.CORSConfig{},
		&config.AuthConfig{SigningAlgorithms: []string{"RS256"}},
		staticKeyfunc{publicKey: &key.PublicKey},
	)

	router := gin.New()
	handler.RegisterRoutes(router)

	server := httptest.NewServer(router)
	t.Cleanup(server.Close)

	return hub, "ws" + strings.TrimPrefix(server.URL, "http") + "/api/v1/ws", key
}

// dialAndAuth connects to the server and authenticates the client.
func dialAndAuth(t *testing.T, url, rawToken string, userID uuid.UUID, hub *Hub) *websocket.Conn {
	t.Helper()

	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("dial websocket: %v", err)
	}

	t.Cleanup(func() {
		_ = conn.Close()
	})

	if err := conn.WriteJSON(authRequest{Token: rawToken}); err != nil {
		t.Fatalf("write auth message: %v", err)
	}

	waitConnected(t, hub, userID)

	return conn
}

// waitConnected waits until the hub has a connection for the user.
func waitConnected(t *testing.T, hub *Hub, userID uuid.UUID) {
	t.Helper()

	deadline := time.Now().Add(time.Second)

	for time.Now().Before(deadline) {
		hub.mu.RLock()
		connected := len(hub.clients[userID]) > 0
		hub.mu.RUnlock()

		if connected {
			return
		}

		time.Sleep(5 * time.Millisecond)
	}

	t.Fatal("client was not registered in the hub")
}

func TestHandlerKeepsAliveWithPingPong(t *testing.T) {
	t.Parallel()

	cfg := &config.WSConfig{
		AuthTimeout:     time.Second,
		WriteTimeout:    time.Second,
		PingInterval:    20 * time.Millisecond,
		PongTimeout:     60 * time.Millisecond,
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		MaxMessageSize:  4096,
	}

	hub, url, key := newTestWSServer(t, cfg)

	userID := uuid.New()
	conn := dialAndAuth(t, url, newToken(t, key, userID, time.Now().Add(time.Minute)), userID, hub)

	messages := make(chan []byte, 1)
	readErr := make(chan error, 1)

	// The client must read to answer pings; gorilla sends pongs from its read loop.
	go func() {
		for {
			_, payload, err := conn.ReadMessage()
			if err != nil {
				readErr <- err

				return
			}

			messages <- payload
		}
	}()

	// Wait longer than the pong timeout: the client answers pings, so the connection stays alive.
	time.Sleep(200 * time.Millisecond)

	event := domain.LLMEvent{UserID: userID, ChatID: uuid.New(), Token: "token"}
	if err := hub.Send(testEntry(t), event); err != nil {
		t.Fatalf("send event: %v", err)
	}

	select {
	case payload := <-messages:
		if !strings.Contains(string(payload), `"token":"token"`) {
			t.Errorf("unexpected payload %s", payload)
		}
	case err := <-readErr:
		t.Fatalf("read event: %v", err)
	case <-time.After(time.Second):
		t.Fatal("expected event")
	}
}

func TestHandlerDisconnectsClientWithoutPong(t *testing.T) {
	t.Parallel()

	cfg := &config.WSConfig{
		AuthTimeout:     time.Second,
		WriteTimeout:    time.Second,
		PingInterval:    20 * time.Millisecond,
		PongTimeout:     60 * time.Millisecond,
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		MaxMessageSize:  4096,
	}

	hub, url, key := newTestWSServer(t, cfg)

	userID := uuid.New()
	conn := dialAndAuth(t, url, newToken(t, key, userID, time.Now().Add(time.Minute)), userID, hub)

	// Do not answer pings, so the server read deadline expires.
	conn.SetPingHandler(func(string) error { return nil })

	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))

	if _, _, err := conn.ReadMessage(); err == nil {
		t.Fatal("expected the connection to be closed")
	}
}

func TestHandlerClosesConnectionWhenTokenExpires(t *testing.T) {
	t.Parallel()

	cfg := &config.WSConfig{
		AuthTimeout:     time.Second,
		WriteTimeout:    time.Second,
		PingInterval:    time.Second,
		PongTimeout:     5 * time.Second,
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		MaxMessageSize:  4096,
	}

	hub, url, key := newTestWSServer(t, cfg)

	userID := uuid.New()
	conn := dialAndAuth(t, url, newToken(t, key, userID, time.Now().Add(2*time.Second)), userID, hub)

	_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))

	_, _, err := conn.ReadMessage()

	var closeErr *websocket.CloseError
	if !errors.As(err, &closeErr) {
		t.Fatalf("got error %v, want websocket close error", err)
	}

	if closeErr.Code != unauthorizedCloseCode {
		t.Errorf("got close code %d, want %d", closeErr.Code, unauthorizedCloseCode)
	}
}
