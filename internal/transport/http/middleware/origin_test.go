package middleware

import "testing"

func TestIsAllowedOrigin(t *testing.T) {
	t.Parallel()

	allowed := []string{"https://example.com", "http://localhost:8080"}

	tests := []struct {
		name   string
		origin string
		want   bool
	}{
		{name: "exact match", origin: "https://example.com", want: true},
		{name: "default https port", origin: "https://example.com:443", want: true},
		{name: "case insensitive host", origin: "https://Example.COM", want: true},
		{name: "trailing slash", origin: "https://example.com/", want: true},
		{name: "explicit port", origin: "http://localhost:8080", want: true},
		{name: "other origin", origin: "https://evil.example", want: false},
		{name: "other scheme", origin: "http://example.com", want: false},
		{name: "null origin", origin: "null", want: false},
		{name: "empty origin", origin: "", want: true},
		{name: "malformed origin", origin: "://bad", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := IsAllowedOrigin(allowed, tt.origin); got != tt.want {
				t.Errorf("IsAllowedOrigin(%q) = %t, want %t", tt.origin, got, tt.want)
			}
		})
	}
}

func TestIsAllowedOriginEmptyList(t *testing.T) {
	t.Parallel()

	if IsAllowedOrigin(nil, "https://example.com") {
		t.Error("got true for non-empty origin with empty allow list, want false")
	}

	if !IsAllowedOrigin(nil, "") {
		t.Error("got false for empty origin with empty allow list, want true")
	}
}
