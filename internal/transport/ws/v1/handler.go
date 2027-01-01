// Package v1 provides the versioned WebSocket transport.
package v1

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/sirupsen/logrus"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/config"
	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/domain"
	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/transport/http/middleware"
)

// unauthorizedCloseCode is an application-specific WebSocket close code
// indicating failed authentication.
const unauthorizedCloseCode = 4401

// authRequest is the first message a client sends after connecting.
type authRequest struct {
	Token string `json:"token"`
}

// errorResponse is an error returned over HTTP or WebSocket.
type errorResponse struct {
	Type    string `json:"type,omitempty"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Handler serves the v1 WebSocket API and registers connections in the hub.
type Handler struct {
	hub            *Hub
	wsConfig       *config.WSConfig
	authConfig     *config.AuthConfig
	allowedOrigins []string
	keys           keyfunc.Keyfunc
	upgrader       websocket.Upgrader
}

// NewHandler creates a v1 WebSocket handler.
// Authentication is performed with the access token sent in the first WebSocket message.
func NewHandler(hub *Hub, wsConfig *config.WSConfig, corsConfig *config.CORSConfig, authConfig *config.AuthConfig, keys keyfunc.Keyfunc) *Handler {
	return &Handler{
		hub:            hub,
		wsConfig:       wsConfig,
		authConfig:     authConfig,
		allowedOrigins: corsConfig.AllowedOrigins,
		keys:           keys,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  wsConfig.ReadBufferSize,
			WriteBufferSize: wsConfig.WriteBufferSize,
			CheckOrigin:     checkOrigin(corsConfig.AllowedOrigins),
		},
	}
}

// RegisterRoutes registers the v1 WebSocket routes on the router.
func (h *Handler) RegisterRoutes(router gin.IRouter) {
	router.GET("/api/v1/ws", h.Upgrade)
}

// Upgrade upgrades the request to a WebSocket connection, authenticates the client
// with the first message, and serves the connection until it is closed.
func (h *Handler) Upgrade(c *gin.Context) {
	entry := logrus.WithFields(logrus.Fields{
		"id":   uuid.NewString(),
		"path": c.Request.URL.Path,
		"ip":   c.ClientIP(),
	})

	if !websocket.IsWebSocketUpgrade(c.Request) {
		logWarn(entry, "websocket upgrade required")

		writeError(
			c,
			http.StatusBadRequest,
			domain.InvalidRequestBody,
			"websocket upgrade required",
		)

		return
	}

	origin := c.Request.Header.Get("Origin")
	if !middleware.IsAllowedOrigin(h.allowedOrigins, origin) {
		logWarn(entry.WithField("origin", origin), "websocket origin not allowed")

		writeError(c, http.StatusForbidden, domain.Forbidden, "origin not allowed")

		return
	}

	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		logError(entry, fmt.Sprintf("failed to upgrade connection to websocket: %v", err))

		return
	}

	userID, expiresAt, err := h.authenticate(conn)
	if err != nil {
		logWarn(entry, fmt.Sprintf("websocket authentication failed: %v", err))

		h.reject(conn)

		return
	}

	userEntry := entry.WithField("user_id", userID.String())

	client := h.hub.Add(userID, conn)
	if client == nil {
		logWarn(userEntry, "websocket hub is closed")
		return
	}

	defer h.hub.Remove(userID, client)

	go h.writeEvents(userEntry, client)

	if !expiresAt.IsZero() {
		timer := time.AfterFunc(time.Until(expiresAt), func() {
			logInfo(userEntry, "websocket access token expired")

			h.closeClient(client, unauthorizedCloseCode, "access token expired")
		})
		defer timer.Stop()
	}

	logInfo(userEntry, "websocket client connected")

	h.listen(userEntry, conn)

	logInfo(userEntry, "websocket client disconnected")
}

// writeEvents sends queued events and ping frames to the client until the connection is closed.
func (h *Handler) writeEvents(entry *logrus.Entry, client *client) {
	ticker := time.NewTicker(h.wsConfig.PingInterval)

	defer ticker.Stop()

	for {
		select {
		case <-client.ctx.Done():
			return
		case payload, ok := <-client.send:
			if !ok {
				return
			}

			client.mu.Lock()
			_ = client.conn.SetWriteDeadline(time.Now().Add(h.wsConfig.WriteTimeout))
			err := client.conn.WriteMessage(websocket.TextMessage, payload)
			client.mu.Unlock()

			if err != nil {
				logError(entry, fmt.Sprintf("failed to write websocket event: %v", err))

				client.stop()

				return
			}
		case <-ticker.C:
			err := client.conn.WriteControl(
				websocket.PingMessage,
				nil,
				time.Now().Add(h.wsConfig.WriteTimeout),
			)
			if err != nil {
				logError(entry, fmt.Sprintf("failed to send websocket ping: %v", err))

				client.stop()

				return
			}
		}
	}
}

// authenticate reads the first client message and validates the access token from it.
func (h *Handler) authenticate(conn *websocket.Conn) (uuid.UUID, time.Time, error) {
	if err := conn.SetReadDeadline(time.Now().Add(h.wsConfig.AuthTimeout)); err != nil {
		return uuid.Nil, time.Time{}, fmt.Errorf("set authentication deadline: %w", err)
	}

	defer func() {
		_ = conn.SetReadDeadline(time.Time{})
	}()

	_, payload, err := conn.ReadMessage()
	if err != nil {
		return uuid.Nil, time.Time{}, fmt.Errorf("read authentication message: %w", err)
	}

	var req authRequest
	if err := json.Unmarshal(payload, &req); err != nil {
		return uuid.Nil, time.Time{}, fmt.Errorf("decode authentication message: %w", err)
	}

	if req.Token == "" {
		return uuid.Nil, time.Time{}, domain.ErrMissingAccessToken
	}

	return h.validateToken(req.Token)
}

// validateToken verifies the access token and returns the user ID and expiration time.
func (h *Handler) validateToken(rawToken string) (uuid.UUID, time.Time, error) {
	methods := h.authConfig.SigningAlgorithms
	if len(methods) == 0 {
		methods = middleware.AllowedSigningMethods
	}

	claims := jwt.MapClaims{}

	_, err := jwt.ParseWithClaims(
		rawToken,
		claims,
		h.keys.Keyfunc,
		jwt.WithValidMethods(methods),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return uuid.Nil, time.Time{}, fmt.Errorf("parse access token: %w", err)
	}

	expiration, err := claims.GetExpirationTime()
	if err != nil {
		return uuid.Nil, time.Time{}, fmt.Errorf("get token expiration: %w", err)
	}

	if expiration == nil {
		return uuid.Nil, time.Time{}, domain.ErrMissingAccessTokenSubject
	}

	subject, ok := claims["sub"].(string)
	if !ok || subject == "" {
		return uuid.Nil, time.Time{}, domain.ErrMissingAccessTokenSubject
	}

	userID, err := uuid.Parse(subject)
	if err != nil {
		return uuid.Nil, time.Time{}, domain.ErrInvalidAccessTokenSubject
	}

	return userID, expiration.Time, nil
}

// listen reads messages from the client until the connection is closed.
func (h *Handler) listen(entry *logrus.Entry, conn *websocket.Conn) {
	conn.SetReadLimit(h.wsConfig.MaxMessageSize)

	_ = conn.SetReadDeadline(time.Now().Add(h.wsConfig.PongTimeout))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(h.wsConfig.PongTimeout))
	})

	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(
				err,
				websocket.CloseNormalClosure,
				websocket.CloseGoingAway,
				websocket.CloseNoStatusReceived,
			) {
				logEntry := entry

				var closeErr *websocket.CloseError
				if errors.As(err, &closeErr) {
					logEntry = entry.WithField("close_code", closeErr.Code)
				}

				logError(logEntry, fmt.Sprintf("websocket read error: %v", err))
			}

			return
		}
	}
}

// closeClient sends a close frame with the given code and stops the client.
func (h *Handler) closeClient(c *client, code int, reason string) {
	_ = c.conn.WriteControl(
		websocket.CloseMessage,
		websocket.FormatCloseMessage(code, reason),
		time.Now().Add(h.wsConfig.WriteTimeout),
	)

	c.stop()
}

// reject notifies the client about failed authentication and closes the connection.
func (h *Handler) reject(conn *websocket.Conn) {
	payload, err := json.Marshal(errorResponse{
		Type:    "error",
		Code:    domain.Unauthorized,
		Message: "unauthorized",
	})
	if err == nil {
		_ = conn.SetWriteDeadline(time.Now().Add(h.wsConfig.WriteTimeout))
		_ = conn.WriteMessage(websocket.TextMessage, payload)
	}

	_ = conn.WriteControl(
		websocket.CloseMessage,
		websocket.FormatCloseMessage(unauthorizedCloseCode, "unauthorized"),
		time.Now().Add(h.wsConfig.WriteTimeout),
	)
	_ = conn.Close()
}

// writeJSON sends a JSON response with the given status code.
func writeJSON(c *gin.Context, statusCode int, payload any) {
	c.JSON(statusCode, payload)
}

// writeError sends an application error as a JSON HTTP response.
func writeError(c *gin.Context, statusCode int, code, message string) {
	writeJSON(c, statusCode, errorResponse{
		Code:    code,
		Message: message,
	})
}

// logInfo logs an informational message.
func logInfo(entry *logrus.Entry, msg string) {
	entry.Info(msg)
}

// logWarn logs a warning message.
func logWarn(entry *logrus.Entry, msg string) {
	entry.Warn(msg)
}

// logError logs an error message.
func logError(entry *logrus.Entry, msg string) {
	entry.Error(msg)
}

// checkOrigin allows non-browser clients and browsers from the allowed origins.
func checkOrigin(allowedOrigins []string) func(*http.Request) bool {
	return func(r *http.Request) bool {
		return middleware.IsAllowedOrigin(allowedOrigins, r.Header.Get("Origin"))
	}
}
