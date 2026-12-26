package middleware

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/domain"
)

//nolint:paralleltest // mutates the global logrus logger
func TestLogging(t *testing.T) {
	originalOutput := logrus.StandardLogger().Out
	originalFormatter := logrus.StandardLogger().Formatter
	originalLevel := logrus.GetLevel()

	t.Cleanup(func() {
		logrus.SetOutput(originalOutput)
		logrus.SetFormatter(originalFormatter)
		logrus.SetLevel(originalLevel)
	})

	logrus.SetLevel(logrus.InfoLevel)
	logrus.SetFormatter(&logrus.JSONFormatter{})

	tests := []struct {
		name          string
		path          string
		err           error
		handlerStatus int
		wantLevel     string
		wantMsg       string
		wantStatus    int
		wantCode      string
	}{
		{
			name:       "successful request",
			path:       "/test",
			wantLevel:  "info",
			wantMsg:    "request completed successfully",
			wantStatus: http.StatusOK,
		},
		{
			name: "client error",
			path: "/test",
			err: domain.NewAppError(
				domain.InvalidRequestBody,
				"invalid request body",
				errors.New("bad request"),
			),
			wantLevel:  "warning",
			wantMsg:    "invalid request body",
			wantStatus: http.StatusBadRequest,
			wantCode:   domain.InvalidRequestBody,
		},
		{
			name: "server error",
			path: "/test",
			err: domain.NewAppError(
				domain.InternalError,
				"failed to create chat",
				errors.New("db error"),
			),
			wantLevel:  "error",
			wantMsg:    "failed to create chat",
			wantStatus: http.StatusInternalServerError,
			wantCode:   domain.InternalError,
		},
		{
			name:          "server response without recorded error",
			path:          "/test",
			handlerStatus: http.StatusInternalServerError,
			wantLevel:     "error",
			wantMsg:       "request completed with error",
			wantStatus:    http.StatusInternalServerError,
		},
		{
			name:       "request without recorded error",
			path:       "/unknown",
			wantLevel:  "warning",
			wantMsg:    "request completed with warning",
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			logrus.SetOutput(&buf)

			router := gin.New()
			router.Use(Logging(), ErrorHandler())
			router.GET("/test", func(c *gin.Context) {
				if tt.err != nil {
					_ = c.Error(tt.err)
					return
				}

				status := tt.handlerStatus
				if status == 0 {
					status = http.StatusOK
				}

				c.JSON(status, gin.H{"status": "ok"})
			})

			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tt.path, nil))

			var entry map[string]any
			if err := json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &entry); err != nil {
				t.Fatalf("decode log entry: %v (log: %q)", err, buf.String())
			}

			if entry["level"] != tt.wantLevel {
				t.Errorf("got level %v, want %q", entry["level"], tt.wantLevel)
			}

			if entry["msg"] != tt.wantMsg {
				t.Errorf("got message %v, want %q", entry["msg"], tt.wantMsg)
			}

			if entry["status_code"] != float64(tt.wantStatus) {
				t.Errorf("got status code %v, want %d", entry["status_code"], tt.wantStatus)
			}

			if entry["method"] != http.MethodGet {
				t.Errorf("got method %v, want %q", entry["method"], http.MethodGet)
			}

			if entry["path"] != tt.path {
				t.Errorf("got path %v, want %q", entry["path"], tt.path)
			}

			if id, ok := entry["id"].(string); !ok || id == "" {
				t.Errorf("got invalid request id %v", entry["id"])
			}

			code, hasCode := entry["code"]
			if tt.wantCode == "" {
				if hasCode {
					t.Errorf("unexpected code field %v", code)
				}
			} else if code != tt.wantCode {
				t.Errorf("got code %v, want %q", code, tt.wantCode)
			}
		})
	}
}
