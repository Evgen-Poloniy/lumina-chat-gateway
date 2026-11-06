package logs

const (
	traceLevel = "trace"
	debugLevel = "debug"
	infoLevel  = "info"
	warnLevel  = "warn"
	errorLevel = "error"
	panicLevel = "panic"
	fatalLevel = "fatal"
)

const (
	textFormat = "text"
	jsonFormat = "json"
)

// Options holds logger configuration.
type Options struct {
	level  string
	format string
}

// Option configures logger options.
type Option func(*Options)

// WithLevel sets log level.
func WithLevel(level string) Option {
	return func(o *Options) {
		o.level = level
	}
}

// WithFormat sets log format.
func WithFormat(format string) Option {
	return func(o *Options) {
		o.format = format
	}
}
