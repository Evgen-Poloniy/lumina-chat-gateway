package middleware

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/sirupsen/logrus"
)

// Logging logs every HTTP request except WebSocket upgrades.
// WebSocket connections are long-lived and are logged by the WebSocket handlers themselves.
func Logging() gin.HandlerFunc {
	return func(c *gin.Context) {
		if websocket.IsWebSocketUpgrade(c.Request) {
			c.Next()

			return
		}

		requestID := uuid.NewString()

		start := time.Now()

		c.Next()

		latency := time.Since(start)
		statusCode := c.Writer.Status()

		entry := logrus.WithFields(map[string]interface{}{
			"id":          requestID,
			"method":      c.Request.Method,
			"path":        c.Request.URL.Path,
			"ip":          c.ClientIP(),
			"latency":     fmt.Sprintf("%v", latency),
			"status_code": statusCode,
		})

		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err

			if val, exists := c.Get(errorCodeKey); exists {
				if v, ok := val.(string); ok {
					entry = entry.WithField("code", v)
				}
			}

			if statusCode >= 500 {
				entry.Error(err.Error())
			} else {
				entry.Warn(err.Error())
			}

			return
		}

		switch {
		case statusCode >= 500:
			entry.Error("request completed with error")
		case statusCode >= 400:
			entry.Warn("request completed with warning")
		default:
			entry.Info("request completed successfully")
		}
	}
}
