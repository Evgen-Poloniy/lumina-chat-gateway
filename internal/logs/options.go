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

// Logger options
type Options struct {
	level  string
	format string
}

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
