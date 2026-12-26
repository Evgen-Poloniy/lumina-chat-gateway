package middleware

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/domain"
)

// errorCodeKey is the context key holding the application error code.
const errorCodeKey = "code"

// httpStatusMap maps an application error code to an HTTP status code.
var httpStatusMap = map[string]int{
	domain.Unauthorized:       http.StatusUnauthorized,
	domain.InvalidRequestBody: http.StatusBadRequest,
	domain.InvalidQueryParam:  http.StatusBadRequest,
	domain.InvalidChatID:      http.StatusBadRequest,
	domain.ChatNotFound:       http.StatusNotFound,
	domain.InternalError:      http.StatusInternalServerError,
}

// Error describes an error returned to the client.
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// ErrorHandler converts errors recorded by handlers into HTTP responses.
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) == 0 {
			return
		}

		var statusCode int
		var code string
		var message string
		err := c.Errors.Last().Err

		// Error mapping
		if appError, ok := errors.AsType[*domain.AppError](err); ok {
			code = appError.Code

			if statusCode, ok = httpStatusMap[appError.Code]; !ok {
				statusCode = http.StatusInternalServerError
			}

			message = appError.Message
		} else {
			statusCode = http.StatusInternalServerError
			code = domain.UnknownError
			message = "unknown error"
		}

		c.Set(errorCodeKey, code)

		c.JSON(statusCode, Error{
			Code:    code,
			Message: message,
		})
	}
}
