package middleware

import (
	"context"
	"fmt"
	"strings"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"golang.org/x/time/rate"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/config"
	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/domain"
)

// bearerScheme is the expected authorization scheme.
const bearerScheme = "Bearer"

// AllowedSigningMethods restricts access tokens to asymmetric algorithms.
var AllowedSigningMethods = []string{
	"RS256", "RS384", "RS512",
	"ES256", "ES384", "ES512",
	"PS256", "PS384", "PS512",
}

// InitKeyfunc starts a background worker that refreshes the IdP public keys
// used to verify access tokens.
func InitKeyfunc(cfg *config.AuthConfig) (keyfunc.Keyfunc, error) {
	override := keyfunc.Override{
		RefreshInterval: cfg.JWKSRefreshInterval,
		RefreshErrorHandlerFunc: func(u string) func(ctx context.Context, err error) {
			return func(_ context.Context, err error) {
				logrus.Errorf("failed to refresh JWKS keys from IdP by URL %s: %v", u, err)
			}
		},
		RefreshUnknownKID: rate.NewLimiter(rate.Every(cfg.UnknownKIDRefreshInterval), 1),
		RateLimitWaitMax:  cfg.UnknownKIDRefreshWaitMax,
	}

	jwks, err := keyfunc.NewDefaultOverrideCtx(context.Background(), []string{cfg.JWKSURL}, override)
	if err != nil {
		return nil, fmt.Errorf("failed to create keyfunc: %w", err)
	}

	return jwks, nil
}

// Auth verifies the Bearer access token from the Authorization header using JWKS.
// The keyfunc refreshes the key set in the background, so rotated keys are picked up automatically.
func Auth(keys keyfunc.Keyfunc, cfg *config.AuthConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		rawToken, err := bearerToken(c.GetHeader("Authorization"))
		if err != nil {
			_ = c.Error(domain.NewAppError(domain.Unauthorized, "unauthorized", err))
			c.Abort()

			return
		}

		claims := jwt.MapClaims{}

		methods := cfg.SigningAlgorithms
		if len(methods) == 0 {
			methods = AllowedSigningMethods
		}

		options := []jwt.ParserOption{
			jwt.WithValidMethods(methods),
			jwt.WithExpirationRequired(),
		}

		if _, err := jwt.ParseWithClaims(rawToken, claims, keys.Keyfunc, options...); err != nil {
			_ = c.Error(domain.NewAppError(domain.Unauthorized, "unauthorized", err))
			c.Abort()

			return
		}

		subject, ok := claims["sub"].(string)
		if !ok || subject == "" {
			_ = c.Error(domain.NewAppError(
				domain.Unauthorized,
				"unauthorized",
				domain.ErrMissingAccessTokenSubject,
			))
			c.Abort()

			return
		}

		userID, err := uuid.Parse(subject)
		if err != nil {
			_ = c.Error(domain.NewAppError(
				domain.Unauthorized,
				"unauthorized",
				domain.ErrInvalidAccessTokenSubject,
			))
			c.Abort()

			return
		}

		roles, ok := claims["roles"].([]any)
		if !ok || len(roles) == 0 {
			_ = c.Error(domain.NewAppError(
				domain.Unauthorized,
				"unauthorized",
				domain.ErrMissingAccessTokenRoles,
			))
			c.Abort()

			return
		}

		c.Set("user_id", userID)
		c.Set("roles", roles)

		c.Next()
	}
}

// MustGetUserID returns the authenticated user ID from the request context.
func MustGetUserID(c *gin.Context) uuid.UUID {
	return c.MustGet("user_id").(uuid.UUID)
}

// bearerToken extracts the token from the Authorization header.
func bearerToken(header string) (string, error) {
	if header == "" {
		return "", domain.ErrMissingAuthorizationHeader
	}

	scheme, token, found := strings.Cut(header, " ")
	if !found || !strings.EqualFold(scheme, bearerScheme) {
		return "", domain.ErrInvalidAuthorizationScheme
	}

	token = strings.TrimSpace(token)
	if token == "" {
		return "", domain.ErrMissingAccessToken
	}

	return token, nil
}
