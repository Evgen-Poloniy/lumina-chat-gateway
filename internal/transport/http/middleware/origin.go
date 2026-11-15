package middleware

import (
	"net"
	"net/url"
	"strings"
)

// IsAllowedOrigin reports whether the request origin is allowed.
// An empty origin is treated as a non-browser client and is allowed.
// The "null" origin is always rejected.
func IsAllowedOrigin(allowed []string, origin string) bool {
	if origin == "" {
		return true
	}

	normalized, ok := normalizeOrigin(origin)
	if !ok {
		return false
	}

	for _, allowedOrigin := range allowed {
		if candidate, ok := normalizeOrigin(allowedOrigin); ok && candidate == normalized {
			return true
		}
	}

	return false
}

// normalizeOrigin returns the scheme and host of the origin with the default
// port made explicit, so equivalent origins compare equal.
func normalizeOrigin(raw string) (string, bool) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "", false
	}

	scheme := strings.ToLower(u.Scheme)
	host := strings.ToLower(u.Hostname())
	port := u.Port()

	if port == "" {
		switch scheme {
		case "http":
			port = "80"
		case "https":
			port = "443"
		}
	}

	if port == "" {
		return scheme + "://" + host, true
	}

	return scheme + "://" + net.JoinHostPort(host, port), true
}
