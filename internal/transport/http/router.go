// Package http provides the root router of the HTTP transport layer.
package http

import (
	"github.com/gin-gonic/gin"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/transport/http/middleware"
	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/transport/http/swagger"
)

// Routes is implemented by handlers that register their routes on a router.
type Routes interface {
	RegisterRoutes(router gin.IRouter)
}

// NewRouter creates the root router with the given handlers registered.
// Handlers may own both versioned and non-versioned routes.
func NewRouter(handlers ...Routes) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	router := gin.New()
	router.Use(
		middleware.Logging(),
		gin.Recovery(),
		middleware.ErrorHandler(),
		middleware.SecureHeaders(),
	)
	for _, handler := range handlers {
		handler.RegisterRoutes(router)
	}

	swagger.RegisterRoutes(router)

	return router
}
