package kafka

import (
	"errors"
	"testing"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/config"
)

func TestNewTransport(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		cfg      *config.KafkaConfig
		wantTLS  bool
		wantSASL bool
		wantErr  bool
	}{
		{
			name: "empty protocol falls back to plaintext",
			cfg:  &config.KafkaConfig{},
		},
		{
			name: "plaintext",
			cfg:  &config.KafkaConfig{SecurityProtocol: securityProtocolPlaintext},
		},
		{
			name:    "ssl enables tls only",
			cfg:     &config.KafkaConfig{SecurityProtocol: securityProtocolSSL},
			wantTLS: true,
		},
		{
			name: "sasl plaintext with plain mechanism",
			cfg: &config.KafkaConfig{
				SecurityProtocol: securityProtocolSASLPlaintext,
				SASLMechanism:    saslMechanismPlain,
				SASLUsername:     "user",
				SASLPassword:     "secret",
			},
			wantSASL: true,
		},
		{
			name: "sasl ssl with scram sha 256",
			cfg: &config.KafkaConfig{
				SecurityProtocol: securityProtocolSASLSSL,
				SASLMechanism:    saslMechanismScramSHA256,
				SASLUsername:     "user",
				SASLPassword:     "secret",
			},
			wantTLS:  true,
			wantSASL: true,
		},
		{
			name: "sasl ssl with scram sha 512",
			cfg: &config.KafkaConfig{
				SecurityProtocol: securityProtocolSASLSSL,
				SASLMechanism:    saslMechanismScramSHA512,
				SASLUsername:     "user",
				SASLPassword:     "secret",
			},
			wantTLS:  true,
			wantSASL: true,
		},
		{
			name:    "unsupported protocol",
			cfg:     &config.KafkaConfig{SecurityProtocol: "SSL_INSECURE"},
			wantErr: true,
		},
		{
			name: "sasl protocol without mechanism",
			cfg: &config.KafkaConfig{
				SecurityProtocol: securityProtocolSASLSSL,
				SASLUsername:     "user",
				SASLPassword:     "secret",
			},
			wantErr: true,
		},
		{
			name:    "sasl protocol without credentials",
			cfg:     &config.KafkaConfig{SecurityProtocol: securityProtocolSASLPlaintext, SASLMechanism: saslMechanismPlain},
			wantErr: true,
		},
		{
			name: "unsupported mechanism",
			cfg: &config.KafkaConfig{
				SecurityProtocol: securityProtocolSASLPlaintext,
				SASLMechanism:    "GSSAPI",
				SASLUsername:     "user",
				SASLPassword:     "secret",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			transport, err := newTransport(tt.cfg)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got := transport.TLS != nil; got != tt.wantTLS {
				t.Errorf("TLS configured = %v, want %v", got, tt.wantTLS)
			}

			if got := transport.SASL != nil; got != tt.wantSASL {
				t.Errorf("SASL configured = %v, want %v", got, tt.wantSASL)
			}
		})
	}
}

func TestNewTransportWithOptions(t *testing.T) {
	t.Parallel()

	cfg := &config.KafkaConfig{SecurityProtocol: securityProtocolPlaintext}

	transport, err := newTransport(cfg,
		WithSecurityProtocol(securityProtocolSASLSSL),
		WithSASLMechanism(saslMechanismPlain),
		WithSASLUsername("user"),
		WithSASLPassword("secret"),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if transport.TLS == nil {
		t.Error("TLS is not configured")
	}

	if transport.SASL == nil {
		t.Error("SASL is not configured")
	}
}

func TestWithSecurityProtocolIgnoresPlaintext(t *testing.T) {
	t.Parallel()

	cfg := &config.KafkaConfig{SecurityProtocol: securityProtocolSSL}

	transport, err := newTransport(cfg, WithSecurityProtocol(securityProtocolPlaintext))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if transport.TLS == nil {
		t.Error("TLS is not configured, plaintext option must be ignored")
	}
}

func TestWithSASLOptionsIgnoreEmpty(t *testing.T) {
	t.Parallel()

	security := &Config{
		SecurityProtocol: securityProtocolSASLSSL,
		SASLMechanism:    saslMechanismPlain,
		SASLUsername:     "user",
		SASLPassword:     "secret",
	}

	options := []Option{
		WithSecurityProtocol(""),
		WithSASLMechanism(""),
		WithSASLUsername(""),
		WithSASLPassword(""),
	}

	for _, opt := range options {
		if err := opt(security); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	}

	want := Config{
		SecurityProtocol: securityProtocolSASLSSL,
		SASLMechanism:    saslMechanismPlain,
		SASLUsername:     "user",
		SASLPassword:     "secret",
	}

	if *security != want {
		t.Errorf("security config = %+v, want %+v", *security, want)
	}
}

func TestNewTransportOptionError(t *testing.T) {
	t.Parallel()

	wantErr := errors.New("option failed")

	_, err := newTransport(&config.KafkaConfig{}, func(*Config) error {
		return wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("got error %v, want %v", err, wantErr)
	}
}

func TestNewClientInvalidSecurity(t *testing.T) {
	t.Parallel()

	client, err := NewClient(&config.KafkaConfig{
		Brokers:          []string{"localhost:9092"},
		SecurityProtocol: "SSL_INSECURE",
	})
	if err == nil {
		_ = client.Close()

		t.Fatal("expected error, got nil")
	}

	if client != nil {
		t.Fatalf("expected nil client, got %v", client)
	}
}
