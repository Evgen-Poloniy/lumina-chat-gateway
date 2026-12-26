package middleware

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/domain"
)

func TestErrorHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		err         error
		wantStatus  int
		wantCode    string
		wantMessage string
	}{
		{
			name:       "no errors",
			wantStatus: http.StatusOK,
		},
		{
			name: "invalid request body",
			err: domain.NewAppError(
				domain.InvalidRequestBody,
				"invalid request body",
				errors.New("bad request"),
			),
			wantStatus:  http.StatusBadRequest,
			wantCode:    domain.InvalidRequestBody,
			wantMessage: "invalid request body",
		},
		{
			name: "invalid chat id",
			err: domain.NewAppError(
				domain.InvalidChatID,
				"invalid chat id",
				errors.New("bad id"),
			),
			wantStatus:  http.StatusBadRequest,
			wantCode:    domain.InvalidChatID,
			wantMessage: "invalid chat id",
		},
		{
			name: "chat not found",
			err: domain.NewAppError(
				domain.ChatNotFound,
				"chat not found",
				errors.New("no rows"),
			),
			wantStatus:  http.StatusNotFound,
			wantCode:    domain.ChatNotFound,
			wantMessage: "chat not found",
		},
		{
			name: "internal error",
			err: domain.NewAppError(
				domain.InternalError,
				"failed to create chat",
				errors.New("db error"),
			),
			wantStatus:  http.StatusInternalServerError,
			wantCode:    domain.InternalError,
			wantMessage: "failed to create chat",
		},
		{
			name: "unknown application error code",
			err: domain.NewAppError(
				"UNKNOWN_CODE",
				"unexpected error",
				errors.New("unexpected"),
			),
			wantStatus:  http.StatusInternalServerError,
			wantCode:    "UNKNOWN_CODE",
			wantMessage: "unexpected error",
		},
		{
			name:        "non application error",
			err:         errors.New("plain error"),
			wantStatus:  http.StatusInternalServerError,
			wantCode:    domain.UnknownError,
			wantMessage: "unknown error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var gotCode string

			router := gin.New()
			router.Use(func(c *gin.Context) {
				c.Next()

				if val, exists := c.Get(errorCodeKey); exists {
					gotCode, _ = val.(string)
				}
			}, ErrorHandler())

			router.GET("/test", func(c *gin.Context) {
				if tt.err != nil {
					_ = c.Error(tt.err)
					return
				}

				c.JSON(http.StatusOK, gin.H{"status": "ok"})
			})

			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/test", nil))

			if rec.Code != tt.wantStatus {
				t.Errorf("got status %d, want %d", rec.Code, tt.wantStatus)
			}

			if gotCode != tt.wantCode {
				t.Errorf("got context code %q, want %q", gotCode, tt.wantCode)
			}

			if tt.wantCode == "" {
				return
			}

			var resp Error
			if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
				t.Fatalf("decode response: %v", err)
			}

			if resp.Code != tt.wantCode {
				t.Errorf("got response code %q, want %q", resp.Code, tt.wantCode)
			}

			if resp.Message != tt.wantMessage {
				t.Errorf("got response message %q, want %q", resp.Message, tt.wantMessage)
			}
		})
	}
}
