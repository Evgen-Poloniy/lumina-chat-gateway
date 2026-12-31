// Package http provides a configurable HTTP server with graceful shutdown.
package http

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strconv"

	"github.com/sirupsen/logrus"
)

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
	} else if s.tlsCertFile == "" && s.tlsKeyFile != "" {
		return errors.New("TLS certificate must be set")
	} else if s.tlsCertFile != "" && s.tlsKeyFile == "" {
		return errors.New("TLS key must be set")
	}

	return s.srv.ListenAndServeTLS(s.tlsCertFile, s.tlsKeyFile)
}

// Shutdown gracefully stops the server, waiting for active requests to complete.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.srv.Shutdown(ctx)
}
