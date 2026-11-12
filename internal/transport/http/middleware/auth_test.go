package middleware

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/config"
	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/domain"
)

const testKeyID = "test-key"

// newTestAuth creates the auth middleware backed by an HTTP JWKS server
// and returns a function that signs tokens with the matching private key.
func newTestAuth(t *testing.T, cfg *config.AuthConfig) (gin.HandlerFunc, func(claims jwt.MapClaims) string) {
	t.Helper()

	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate rsa key: %v", err)
	}

	jwksBody, err := json.Marshal(map[string]any{
		"keys": []map[string]string{
			{
				"kty": "RSA",
				"kid": testKeyID,
				"use": "sig",
				"alg": "RS256",
				"n":   base64.RawURLEncoding.EncodeToString(privateKey.PublicKey.N.Bytes()),
				"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(privateKey.PublicKey.E)).Bytes()),
			},
		},
	})
	if err != nil {
		t.Fatalf("marshal jwks: %v", err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(jwksBody)
	}))
	t.Cleanup(server.Close)

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	keys, err := keyfunc.NewDefaultCtx(ctx, []string{server.URL})
	if err != nil {
		t.Fatalf("create keyfunc: %v", err)
	}

	sign := func(claims jwt.MapClaims) string {
		token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
		token.Header["kid"] = testKeyID

		signed, err := token.SignedString(privateKey)
		if err != nil {
			t.Fatalf("sign token: %v", err)
		}

		return signed
	}

	return Auth(keys, cfg), sign
}

func TestInitKeyfunc(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"keys":[]}`))
	}))
	t.Cleanup(server.Close)

	jwks, err := InitKeyfunc(&config.AuthConfig{
		JWKSURL:                   server.URL,
		JWKSRefreshInterval:       time.Hour,
		UnknownKIDRefreshInterval: 5 * time.Minute,
		UnknownKIDRefreshWaitMax:  time.Minute,
	})
	if err != nil {
		t.Fatalf("init keyfunc: %v", err)
	}

	if jwks == nil {
		t.Fatal("expected keyfunc, got nil")
	}
}

func TestInitKeyfunc_InvalidURL(t *testing.T) {
	cfg := &config.AuthConfig{
		JWKSURL:                   "://invalid",
		JWKSRefreshInterval:       time.Hour,
		UnknownKIDRefreshInterval: 5 * time.Minute,
		UnknownKIDRefreshWaitMax:  time.Minute,
	}

	if _, err := InitKeyfunc(cfg); err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestAuth_DefaultSigningAlgorithms(t *testing.T) {
	gin.SetMode(gin.TestMode)

	auth, sign := newTestAuth(t, &config.AuthConfig{})

	token := sign(jwt.MapClaims{
		"sub": "user-1",
		"exp": time.Now().Add(time.Hour).Unix(),
	})

	router := gin.New()
	router.Use(ErrorHandler(), auth)
	router.GET("/test", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("got status %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)

	cfg := &config.AuthConfig{
		SigningAlgorithms: []string{"RS256"},
	}

	auth, sign := newTestAuth(t, cfg)

	now := time.Now()

	validClaims := jwt.MapClaims{
		"sub": "user-1",
		"exp": now.Add(time.Hour).Unix(),
	}

	expiredClaims := jwt.MapClaims{
		"sub": "user-1",
		"exp": now.Add(-time.Minute).Unix(),
	}

	hsToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, validClaims).
		SignedString([]byte("secret"))
	if err != nil {
		t.Fatalf("sign hs256 token: %v", err)
	}

	validToken := sign(validClaims)

	tests := []struct {
		name        string
		header      string
		wantStatus  int
		wantCode    string
		wantHandler bool
	}{
		{
			name:        "valid token",
			header:      "Bearer " + validToken,
			wantStatus:  http.StatusOK,
			wantHandler: true,
		},
		{
			name:       "missing authorization header",
			wantStatus: http.StatusUnauthorized,
			wantCode:   domain.Unauthorized,
		},
		{
			name:       "wrong scheme",
			header:     "Token " + validToken,
			wantStatus: http.StatusUnauthorized,
			wantCode:   domain.Unauthorized,
		},
		{
			name:       "empty token",
			header:     "Bearer ",
			wantStatus: http.StatusUnauthorized,
			wantCode:   domain.Unauthorized,
		},
		{
			name:       "malformed token",
			header:     "Bearer invalid.token.value",
			wantStatus: http.StatusUnauthorized,
			wantCode:   domain.Unauthorized,
		},
		{
			name:       "expired token",
			header:     "Bearer " + sign(expiredClaims),
			wantStatus: http.StatusUnauthorized,
			wantCode:   domain.Unauthorized,
		},
		{
			name:       "unsupported signing method",
			header:     "Bearer " + hsToken,
			wantStatus: http.StatusUnauthorized,
			wantCode:   domain.Unauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handlerCalled := false
			var gotSubject any

			router := gin.New()
			router.Use(ErrorHandler(), auth)
			router.GET("/test", func(c *gin.Context) {
				handlerCalled = true

				if claims, ok := c.Get(claimsContextKey); ok {
					if mapClaims, ok := claims.(jwt.MapClaims); ok {
						gotSubject = mapClaims["sub"]
					}
				}

				c.Status(http.StatusOK)
			})

			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			if tt.header != "" {
				req.Header.Set("Authorization", tt.header)
			}

			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("got status %d, want %d", rec.Code, tt.wantStatus)
			}

			if handlerCalled != tt.wantHandler {
				t.Errorf("got handler called %t, want %t", handlerCalled, tt.wantHandler)
			}

			if tt.wantCode != "" {
				var resp Error
				if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
					t.Fatalf("decode error response: %v", err)
				}

				if resp.Code != tt.wantCode {
					t.Errorf("got error code %q, want %q", resp.Code, tt.wantCode)
				}
			}

			if tt.wantHandler && gotSubject != "user-1" {
				t.Errorf("got subject %v, want %q", gotSubject, "user-1")
			}
		})
	}
}
