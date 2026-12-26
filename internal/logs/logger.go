package logs

import (
	"github.com/sirupsen/logrus"
)

// timestampFormat is the timestamp layout used by logrus formatters.
const timestampFormat = "2006-01-02 15:04:05"

// SetupLogger configures the global logrus logger.
func SetupLogger(opts ...Option) {
	options := &Options{
		level:  warnLevel,
		format: jsonFormat,
	}

	for _, opt := range opts {
		opt(options)
	}

	// Set logrus level.
	switch options.level {
	case traceLevel:
		logrus.SetLevel(logrus.TraceLevel)
	case debugLevel:
		logrus.SetLevel(logrus.DebugLevel)
	case infoLevel:
		logrus.SetLevel(logrus.InfoLevel)
	case warnLevel:
		logrus.SetLevel(logrus.WarnLevel)
	case errorLevel:
		logrus.SetLevel(logrus.ErrorLevel)
	case panicLevel:
		logrus.SetLevel(logrus.PanicLevel)
	case fatalLevel:
		logrus.SetLevel(logrus.FatalLevel)
	default:
		logrus.SetLevel(logrus.InfoLevel)
	}

	// Set logrus format.
	switch options.format {
	case textFormat:
		logrus.SetFormatter(&logrus.TextFormatter{
			TimestampFormat: timestampFormat,
		})
	default:
		logrus.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: timestampFormat,
		})
	}
}
