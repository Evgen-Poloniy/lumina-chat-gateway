package postgres

import "time"

// Options holds PostgreSQL connection pool settings.
type Options struct {
	maxOpenConns        int
	maxIdleConns        int
	connMaxLifetime     time.Duration
	connMaxIdleLifetime time.Duration
}

// Option configures the PostgreSQL connection pool.
type Option func(*Options)

// WithMaxOpenConns sets the maximum number of open connections to the database.
func WithMaxOpenConns(n int) Option {
	return func(o *Options) {
		o.maxOpenConns = n
	}
}

// WithMaxIdleConns sets the maximum number of idle connections to the database.
func WithMaxIdleConns(n int) Option {
	return func(o *Options) {
		o.maxIdleConns = n
	}
}

// WithConnMaxLifetime sets the maximum amount of time a connection may be reused.
func WithConnMaxLifetime(d time.Duration) Option {
	return func(o *Options) {
		o.connMaxLifetime = d
	}
}

// WithConnMaxIdleLifetime sets the maximum amount of time a connection may be idle.
func WithConnMaxIdleLifetime(d time.Duration) Option {
	return func(o *Options) {
		o.connMaxIdleLifetime = d
	}
}
