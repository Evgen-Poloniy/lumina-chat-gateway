package http

import "time"

// Default server parameters.
const (
	defaultHost              = ""
	defaultPort              = 8080
	defaultReadTimeout       = 10 * time.Second
	defaultReadHeaderTimeout = 10 * time.Second
	defaultWriteTimeout      = 10 * time.Second
	defaultIdleTimeout       = 10 * time.Second
	defaultMaxHeaderBytes    = 1 << 20
)

// options holds the internal server parameters configurable via Option.
type options struct {
	host              string
	port              int
	readTimeout       time.Duration
	readHeaderTimeout time.Duration
	writeTimeout      time.Duration
	idleTimeout       time.Duration
	maxHeaderBytes    int
	tlsCertFile       string
	tlsKeyFile        string
}

// Option configures the HTTP server.
type Option func(*options)

// WithHost sets the host the server listens on.
func WithHost(host string) Option {
	return func(o *options) {
		o.host = host
	}
}

// WithPort sets the port the server listens on.
func WithPort(port int) Option {
	return func(o *options) {
		o.port = port
	}
}

// WithReadTimeout sets the request read timeout.
func WithReadTimeout(timeout time.Duration) Option {
	return func(o *options) {
		o.readTimeout = timeout
	}
}

// WithReadHeaderTimeout sets the request header read timeout.
func WithReadHeaderTimeout(timeout time.Duration) Option {
	return func(o *options) {
		o.readHeaderTimeout = timeout
	}
}

// WithWriteTimeout sets the response write timeout.
func WithWriteTimeout(timeout time.Duration) Option {
	return func(o *options) {
		o.writeTimeout = timeout
	}
}

// WithIdleTimeout sets the keep-alive connection idle timeout.
func WithIdleTimeout(timeout time.Duration) Option {
	return func(o *options) {
		o.idleTimeout = timeout
	}
}

// WithMaxHeaderBytes sets the maximum size of request headers in bytes.
func WithMaxHeaderBytes(size int) Option {
	return func(o *options) {
		o.maxHeaderBytes = size
	}
}

// WithTLS enables TLS with the given certificate and key files.
func WithTLS(certFile, keyFile string) Option {
	return func(o *options) {
		o.tlsCertFile = certFile
		o.tlsKeyFile = keyFile
	}
}
