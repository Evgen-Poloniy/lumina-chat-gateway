package config

import (
	"fmt"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/ilyakaznacheev/cleanenv"
)

const (
	DefaultConfigPath = "configs/config.yml"
)

// ServerConfig represents config with tags from cleanenv library.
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

// LoggerConfig represents logging config from config.yml.
type LoggerConfig struct {
	Level  string `yaml:"level" env-default:"info" validate:"oneof=trace debug info warn error panic fatal"`
	Format string `yaml:"format" env-default:"json" validate:"oneof=text json"`
}

// AuthConfig represents authentication config.
type AuthConfig struct {
	ApiKey string `env:"API_KEY" env-required:"true"`
}

// CORSConfig represents the cross-origin resource sharing policy.
type CORSConfig struct {
	AllowedOrigin    string        `yaml:"allowed_origin"`
	AllowedMethods   []string      `yaml:"allowed_methods"`
	AllowedHeaders   []string      `yaml:"allowed_headers"`
	AllowCredentials bool          `yaml:"allow_credentials"`
	MaxAge           time.Duration `yaml:"max_age"`
}

// Config represents dataclass with all configs.
type Config struct {
	Server ServerConfig `yaml:"server"`
	Logger LoggerConfig `yaml:"logger"`
	CORS   CORSConfig   `yaml:"cors"`
	Auth   AuthConfig   `yaml:"auth"`
}

// LoadConfig load config.
func LoadConfig(path string) (*Config, error) {
	var cfg Config
	if err := cleanenv.ReadConfig(path, &cfg); err != nil {
		return nil, err
	}

	validate := validator.New()

	if err := validate.Struct(cfg.Logger); err != nil {
		return nil, fmt.Errorf("invalid logger config: %w", err)
	}

	return &cfg, nil
}
