package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/config"
)

func TestCORS(t *testing.T) {
	gin.SetMode(gin.TestMode)

	corsConfig := &config.CORSConfig{
		AllowedOrigin:    "https://example.com",
		AllowCredentials: true,
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowedMethods:   []string{"GET", "POST"},
		MaxAge:           300 * time.Second,
	}

	tests := []struct {
		name        string
		method      string
		wantStatus  int
		wantHandler bool
	}{
		{
			name:        "regular request",
			method:      http.MethodGet,
			wantStatus:  http.StatusOK,
			wantHandler: true,
		},
		{
			name:        "preflight request",
			method:      http.MethodOptions,
			wantStatus:  http.StatusNoContent,
			wantHandler: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handlerCalled := false

			router := gin.New()
			router.Use(CORS(corsConfig))
			router.Any("/test", func(c *gin.Context) {
				handlerCalled = true
				c.Status(http.StatusOK)
			})

			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest(tt.method, "/test", nil))

			if rec.Code != tt.wantStatus {
				t.Errorf("got status %d, want %d", rec.Code, tt.wantStatus)
			}

			if handlerCalled != tt.wantHandler {
				t.Errorf("got handler called %t, want %t", handlerCalled, tt.wantHandler)
			}

			headers := map[string]string{
				"Access-Control-Allow-Origin":      corsConfig.AllowedOrigin,
				"Access-Control-Allow-Credentials": "true",
				"Access-Control-Allow-Headers":     "Content-Type, Authorization",
				"Access-Control-Allow-Methods":     "GET, POST",
				"Access-Control-Max-Age":           "300",
			}

			for header, want := range headers {
				if got := rec.Header().Get(header); got != want {
					t.Errorf("got header %q = %q, want %q", header, got, want)
				}
			}
		})
	}
}
