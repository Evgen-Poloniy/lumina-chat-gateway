// Package http provides a configurable HTTP server with graceful shutdown.
package http

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/sirupsen/logrus"
)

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

// Server is an HTTP server.
type Server struct {
	srv         *http.Server
	tlsCertFile string
	tlsKeyFile  string
}

// NewServer creates an HTTP server with the given handler (router)
// and returns a pointer to it.
func NewServer(handler http.Handler, opts ...Option) *Server {
	o := options{
		host:              defaultHost,
		port:              defaultPort,
		readTimeout:       defaultReadTimeout,
		readHeaderTimeout: defaultReadHeaderTimeout,
		writeTimeout:      defaultWriteTimeout,
		idleTimeout:       defaultIdleTimeout,
		maxHeaderBytes:    defaultMaxHeaderBytes,
	}

	for _, opt := range opts {
		opt(&o)
	}

	return &Server{
		srv: &http.Server{
			Addr:              net.JoinHostPort(o.host, strconv.Itoa(o.port)),
			Handler:           handler,
			ReadTimeout:       o.readTimeout,
			ReadHeaderTimeout: o.readHeaderTimeout,
			WriteTimeout:      o.writeTimeout,
			IdleTimeout:       o.idleTimeout,
			MaxHeaderBytes:    o.maxHeaderBytes,
		},
		tlsCertFile: o.tlsCertFile,
		tlsKeyFile:  o.tlsKeyFile,
	}
}

// Start starts the HTTP server.
// It serves over TLS when both certificate and key files are configured,
// otherwise it serves plain HTTP.
func (s *Server) Start() error {
	if s.tlsCertFile == "" && s.tlsKeyFile == "" {
		logrus.Warn("server is running without TLS protocol")
		return s.srv.ListenAndServe()
	}

	if s.tlsCertFile == "" || s.tlsKeyFile == "" {
		return errors.New("TLS certificate and key files must be set")
	}

	return s.srv.ListenAndServeTLS(s.tlsCertFile, s.tlsKeyFile)
}

// Shutdown gracefully stops the server, waiting for active requests to complete.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.srv.Shutdown(ctx)
}
