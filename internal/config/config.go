package config

import (
	"fmt"
	"net"
	"net/url"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/ilyakaznacheev/cleanenv"
)

const (
	// DefaultConfigPath is the default path to the configuration file.
	DefaultConfigPath = "configs/config.yml"
)

// ServerConfig represents the HTTP server configuration.
type ServerConfig struct {
	Host                    string        `env:"API_HOST" env-required:"true"`
	Port                    int           `env:"API_PORT" env-required:"true"`
	MaxHeaderBytes          int           `yaml:"max_header_bytes" env-default:"1048576"`
	TLSCertFile             string        `yaml:"tls_cert_file"`
	TLSKeyFile              string        `yaml:"tls_key_file"`
	ReadTimeout             time.Duration `yaml:"read_timeout" env-default:"4s"`
	WriteTimeout            time.Duration `yaml:"write_timeout" env-default:"10s"`
	TimeForGracefulShutdown time.Duration `yaml:"time_for_graceful_shutdown" env-default:"10s"`
	ReadHeaderTimeout       time.Duration `yaml:"read_header_timeout" env-default:"2s"`
	IdleTimeout             time.Duration `yaml:"idle_timeout" env-default:"60s"`
}

// WSConfig represents the WebSocket transport configuration.
type WSConfig struct {
	AuthTimeout     time.Duration `yaml:"auth_timeout" env-default:"10s" validate:"gt=0"`
	WriteTimeout    time.Duration `yaml:"write_timeout" env-default:"10s" validate:"gt=0"`
	PingInterval    time.Duration `yaml:"ping_interval" env-default:"30s" validate:"gt=0"`
	PongTimeout     time.Duration `yaml:"pong_timeout" env-default:"60s" validate:"gt=0"`
	ReadBufferSize  int           `yaml:"read_buffer_size" env-default:"1024" validate:"gt=0"`
	WriteBufferSize int           `yaml:"write_buffer_size" env-default:"1024" validate:"gt=0"`
	MaxMessageSize  int64         `yaml:"max_message_size" env-default:"4096" validate:"gt=0"`
}

// LoggerConfig represents the logging configuration.
type LoggerConfig struct {
	Level  string `yaml:"level" env-default:"info" validate:"oneof=trace debug info warn error panic fatal"`
	Format string `yaml:"format" env-default:"json" validate:"oneof=text json"`
}

// AuthConfig represents authentication config.
type AuthConfig struct {
	JWKSURL           string   `yaml:"jwks_url" env-required:"true"`
	SigningAlgorithms []string `yaml:"allowed_signing_algorithms" env-default:"RS256"`
	IdPApiKey         string   `env:"IDP_API_KEY" env-required:"true"`

	// JWKSRefreshInterval is the period of the background JWKS refresh.
	JWKSRefreshInterval time.Duration `yaml:"jwks_refresh_interval" env-default:"1h"`

	// UnknownKIDRefreshInterval is the minimum interval between on-demand
	// JWKS refreshes triggered by a token with an unknown key ID.
	UnknownKIDRefreshInterval time.Duration `yaml:"unknown_kid_refresh_interval" env-default:"5m"`

	// UnknownKIDRefreshWaitMax is the maximum time a token check waits for
	// the on-demand JWKS refresh rate limiter.
	UnknownKIDRefreshWaitMax time.Duration `yaml:"unknown_kid_refresh_wait_max" env-default:"1m"`
}

// LLMConfig represents the LLM service configuration.
type LLMConfig struct {
	ChatNameMaxLength int `yaml:"chat_name_max_length" env:"CHAT_NAME_MAX_LENGTH" env-default:"30" validate:"required,gt=0"`
}

// PostgresConfig represents the PostgreSQL configuration.
type PostgresConfig struct {
	Host                string        `env:"DB_HOST" validate:"required"`
	Port                string        `env:"DB_PORT" validate:"required"`
	Username            string        `env:"DB_USER" validate:"required"`
	Password            string        `env:"DB_PASSWORD" validate:"required"`
	DBName              string        `env:"DB_NAME" validate:"required"`
	SSLMode             string        `env:"SSL_MODE" validate:"required,oneof=disable require"`
	MaxOpenConns        int           `yaml:"max_open_conns" env:"DB_MAX_OPEN_CONNS" env-default:"25"`
	MaxIdleConns        int           `yaml:"max_idle_conns" env:"DB_MAX_IDLE_CONNS" env-default:"25"`
	ConnMaxLifetime     time.Duration `yaml:"conn_max_lifetime" env:"DB_CONN_MAX_LIFETIME" env-default:"5m"`
	ConnMaxIdleLifetime time.Duration `yaml:"conn_max_idle_lifetime" env:"DB_CONN_MAX_IDLE_LIFETIME" env-default:"2m"`
}

// DSN returns the PostgreSQL connection string.
func (c PostgresConfig) DSN() string {
	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(c.Username, c.Password),
		Host:   net.JoinHostPort(c.Host, c.Port),
		Path:   "/" + c.DBName,
	}

	query := u.Query()
	query.Set("sslmode", c.SSLMode)
	u.RawQuery = query.Encode()

	return u.String()
}

// RedisConfig represents the Redis Pub/Sub configuration.
type RedisConfig struct {
	Host         string        `env:"REDIS_HOST" env-required:"true"`
	Port         string        `env:"REDIS_PORT" env-required:"true"`
	Password     string        `env:"REDIS_PASSWORD"`
	DB           int           `yaml:"db" env:"REDIS_DB" env-default:"0"`
	Channel      string        `yaml:"channel" env:"REDIS_EVENT_CHANNEL" env-default:"events:llm" validate:"required"`
	DialTimeout  time.Duration `yaml:"dial_timeout" env:"REDIS_DIAL_TIMEOUT" env-default:"5s" validate:"gt=0"`
	ReadTimeout  time.Duration `yaml:"read_timeout" env:"REDIS_READ_TIMEOUT" env-default:"3s" validate:"gt=0"`
	WriteTimeout time.Duration `yaml:"write_timeout" env:"REDIS_WRITE_TIMEOUT" env-default:"3s" validate:"gt=0"`
}

// Addr returns the Redis host:port address.
func (c RedisConfig) Addr() string {
	return net.JoinHostPort(c.Host, c.Port)
}

// KafkaConfig represents the Kafka producer configuration.
type KafkaConfig struct {
	Brokers      []string      `yaml:"brokers" env:"KAFKA_BOOTSTRAP_SERVERS" env-required:"true" validate:"required,min=1,dive,required"`
	Topic        string        `yaml:"topic" env:"KAFKA_REQUEST_TOPIC" env-default:"llm.requests" validate:"required"`
	ClientID     string        `yaml:"client_id" env:"KAFKA_CLIENT_ID" env-default:"lumina-gateway"`
	MaxAttempts  int           `yaml:"max_attempts" env:"KAFKA_MAX_ATTEMPTS" env-default:"3" validate:"gt=0"`
	BatchSize    int           `yaml:"batch_size" env:"KAFKA_BATCH_SIZE" env-default:"100" validate:"gt=0"`
	BatchTimeout time.Duration `yaml:"batch_timeout" env:"KAFKA_BATCH_TIMEOUT" env-default:"10ms" validate:"gt=0"`
	WriteTimeout time.Duration `yaml:"write_timeout" env:"KAFKA_WRITE_TIMEOUT" env-default:"10s" validate:"gt=0"`

	// SecurityProtocol is the connection security protocol.
	SecurityProtocol string `yaml:"security_protocol" env:"KAFKA_SECURITY_PROTOCOL" env-default:"PLAINTEXT" validate:"oneof=PLAINTEXT SSL SASL_PLAINTEXT SASL_SSL"`

	// SASLMechanism is the SASL authentication mechanism.
	// It is required for the SASL security protocols.
	SASLMechanism string `yaml:"sasl_mechanism" env:"KAFKA_SASL_MECHANISM" validate:"omitempty,oneof=PLAIN SCRAM-SHA-256 SCRAM-SHA-512"`
	SASLUsername  string `yaml:"sasl_username" env:"KAFKA_USER"`
	SASLPassword  string `yaml:"sasl_password" env:"KAFKA_PASSWORD"`
}

// CORSConfig represents the cross-origin resource sharing policy.
type CORSConfig struct {
	AllowedOrigins   []string      `yaml:"allowed_origins" validate:"required,min=1,dive,required"`
	AllowedMethods   []string      `yaml:"allowed_methods"`
	AllowedHeaders   []string      `yaml:"allowed_headers"`
	AllowCredentials bool          `yaml:"allow_credentials"`
	MaxAge           time.Duration `yaml:"max_age"`
}

// Config represents the application configuration.
type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Logger   LoggerConfig   `yaml:"logger"`
	WS       WSConfig       `yaml:"ws"`
	CORS     CORSConfig     `yaml:"cors"`
	Auth     AuthConfig     `yaml:"auth"`
	LLM      LLMConfig      `yaml:"llm"`
	Postgres PostgresConfig `yaml:"postgres"`
	Redis    RedisConfig    `yaml:"redis"`
	Kafka    KafkaConfig    `yaml:"kafka"`
}

// LoadConfig loads the configuration from the given path.
func LoadConfig(path string) (*Config, error) {
	var cfg Config
	if err := cleanenv.ReadConfig(path, &cfg); err != nil {
		return nil, err
	}

	validate := validator.New()

	if err := validate.Struct(cfg.Logger); err != nil {
		return nil, fmt.Errorf("invalid logger config: %w", err)
	}

	if err := validate.Struct(cfg.WS); err != nil {
		return nil, fmt.Errorf("invalid ws config: %w", err)
	}

	if err := validate.Struct(cfg.CORS); err != nil {
		return nil, fmt.Errorf("invalid cors config: %w", err)
	}

	if err := validate.Struct(cfg.LLM); err != nil {
		return nil, fmt.Errorf("invalid llm config: %w", err)
	}

	if err := validate.Struct(cfg.Postgres); err != nil {
		return nil, fmt.Errorf("invalid postgres config: %w", err)
	}

	if err := validate.Struct(cfg.Redis); err != nil {
		return nil, fmt.Errorf("invalid redis config: %w", err)
	}

	if err := validate.Struct(cfg.Kafka); err != nil {
		return nil, fmt.Errorf("invalid kafka config: %w", err)
	}

	return &cfg, nil
}
