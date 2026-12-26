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
	t.Parallel()

	corsConfig := &config.CORSConfig{
		AllowedOrigins:   []string{"https://example.com"},
		AllowCredentials: true,
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowedMethods:   []string{"GET", "POST"},
		MaxAge:           300 * time.Second,
	}

	tests := []struct {
		name        string
		method      string
		origin      string
		wantStatus  int
		wantHandler bool
		wantAllow   string
	}{
		{
			name:        "allowed origin",
			method:      http.MethodGet,
			origin:      "https://example.com",
			wantStatus:  http.StatusOK,
			wantHandler: true,
			wantAllow:   "https://example.com",
		},
		{
			name:        "disallowed origin",
			method:      http.MethodGet,
			origin:      "https://evil.example",
			wantStatus:  http.StatusOK,
			wantHandler: true,
			wantAllow:   "",
		},
		{
			name:        "no origin",
			method:      http.MethodGet,
			wantStatus:  http.StatusOK,
			wantHandler: true,
			wantAllow:   "",
		},
		{
			name:        "preflight allowed origin",
			method:      http.MethodOptions,
			origin:      "https://example.com",
			wantStatus:  http.StatusNoContent,
			wantHandler: false,
			wantAllow:   "https://example.com",
		},
		{
			name:        "preflight disallowed origin",
			method:      http.MethodOptions,
			origin:      "https://evil.example",
			wantStatus:  http.StatusNoContent,
			wantHandler: false,
			wantAllow:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			handlerCalled := false

			router := gin.New()
			router.Use(CORS(corsConfig))
			router.Any("/test", func(c *gin.Context) {
				handlerCalled = true
				c.Status(http.StatusOK)
			})

			req := httptest.NewRequest(tt.method, "/test", nil)
			if tt.origin != "" {
				req.Header.Set("Origin", tt.origin)
			}

			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("got status %d, want %d", rec.Code, tt.wantStatus)
			}

			if handlerCalled != tt.wantHandler {
				t.Errorf("got handler called %t, want %t", handlerCalled, tt.wantHandler)
			}

			if got := rec.Header().Get("Access-Control-Allow-Origin"); got != tt.wantAllow {
				t.Errorf("got Access-Control-Allow-Origin %q, want %q", got, tt.wantAllow)
			}

			if got := rec.Header().Get("Vary"); got != "Origin" {
				t.Errorf("got Vary %q, want %q", got, "Origin")
			}

			if tt.wantAllow == "" {
				return
			}

			headers := map[string]string{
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
