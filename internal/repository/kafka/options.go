package kafka

import (
	"crypto/tls"
	"errors"
	"fmt"

	"github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/sasl"
	"github.com/segmentio/kafka-go/sasl/plain"
	"github.com/segmentio/kafka-go/sasl/scram"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/config"
)

// Kafka security protocols supported by the client.
const (
	securityProtocolPlaintext     = "PLAINTEXT"
	securityProtocolSSL           = "SSL"
	securityProtocolSASLPlaintext = "SASL_PLAINTEXT"
	securityProtocolSASLSSL       = "SASL_SSL"
)

// SASL mechanisms supported by the client.
const (
	saslMechanismPlain       = "PLAIN"
	saslMechanismScramSHA256 = "SCRAM-SHA-256"
	saslMechanismScramSHA512 = "SCRAM-SHA-512"
)

// Config represents the Kafka connection security settings.
type Config struct {
	SecurityProtocol string
	SASLMechanism    string
	SASLUsername     string
	SASLPassword     string
}

// Option customizes the Kafka connection security settings.
type Option func(cfg *Config) error

// WithSecurityProtocol sets the communication protocol (e.g. SSL, SASL_SSL).
// It ignores empty strings and the unencrypted PLAINTEXT protocol.
func WithSecurityProtocol(protocol string) Option {
	return func(cfg *Config) error {
		if protocol == "" || protocol == securityProtocolPlaintext {
			return nil
		}

		cfg.SecurityProtocol = protocol

		return nil
	}
}

// WithSASLMechanism sets the SASL authentication mechanism (e.g. PLAIN, SCRAM-SHA-512).
func WithSASLMechanism(mechanism string) Option {
	return func(cfg *Config) error {
		if mechanism == "" {
			return nil
		}

		cfg.SASLMechanism = mechanism

		return nil
	}
}

// WithSASLUsername sets the username for SASL authentication.
func WithSASLUsername(username string) Option {
	return func(cfg *Config) error {
		if username == "" {
			return nil
		}

		cfg.SASLUsername = username

		return nil
	}
}

// WithSASLPassword sets the password for SASL authentication.
func WithSASLPassword(password string) Option {
	return func(cfg *Config) error {
		if password == "" {
			return nil
		}

		cfg.SASLPassword = password

		return nil
	}
}

// newTransport creates a Kafka transport with the configured TLS and SASL settings.
func newTransport(cfg *config.KafkaConfig, opts ...Option) (*kafka.Transport, error) {
	security, err := newSecurityConfig(cfg, opts...)
	if err != nil {
		return nil, err
	}

	transport := &kafka.Transport{
		ClientID: cfg.ClientID,
	}

	switch security.SecurityProtocol {
	case "", securityProtocolPlaintext:
		return transport, nil

	case securityProtocolSSL:
		transport.TLS = newTLSConfig()

		return transport, nil

	case securityProtocolSASLPlaintext, securityProtocolSASLSSL:
		mechanism, err := newSASLMechanism(security)
		if err != nil {
			return nil, err
		}

		transport.SASL = mechanism

		if security.SecurityProtocol == securityProtocolSASLSSL {
			transport.TLS = newTLSConfig()
		}

		return transport, nil

	default:
		return nil, fmt.Errorf("unsupported kafka security protocol %q", security.SecurityProtocol)
	}
}

// newSecurityConfig applies the options on top of the application configuration.
func newSecurityConfig(cfg *config.KafkaConfig, opts ...Option) (*Config, error) {
	security := &Config{
		SecurityProtocol: cfg.SecurityProtocol,
		SASLMechanism:    cfg.SASLMechanism,
		SASLUsername:     cfg.SASLUsername,
		SASLPassword:     cfg.SASLPassword,
	}

	for _, opt := range opts {
		if err := opt(security); err != nil {
			return nil, err
		}
	}

	return security, nil
}

// newTLSConfig returns the TLS configuration used for secured connections.
func newTLSConfig() *tls.Config {
	return &tls.Config{MinVersion: tls.VersionTLS12}
}

// newSASLMechanism builds the SASL mechanism from the security settings.
func newSASLMechanism(cfg *Config) (sasl.Mechanism, error) {
	if cfg.SASLUsername == "" || cfg.SASLPassword == "" {
		return nil, errors.New("kafka sasl username and password are required")
	}

	switch cfg.SASLMechanism {
	case saslMechanismPlain:
		return plain.Mechanism{
			Username: cfg.SASLUsername,
			Password: cfg.SASLPassword,
		}, nil

	case saslMechanismScramSHA256:
		return scram.Mechanism(scram.SHA256, cfg.SASLUsername, cfg.SASLPassword)

	case saslMechanismScramSHA512:
		return scram.Mechanism(scram.SHA512, cfg.SASLUsername, cfg.SASLPassword)

	case "":
		return nil, errors.New("kafka sasl mechanism is required for the SASL security protocol")

	default:
		return nil, fmt.Errorf("unsupported kafka sasl mechanism %q", cfg.SASLMechanism)
	}
}
