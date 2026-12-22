package kafka

import (
	"github.com/twmb/franz-go/pkg/kgo"
	"go.uber.org/zap"
)

// clientLogger writes the Kafka client's warnings and errors, such as a broker it
// can't reach, to the service's log. The client never logs a message's content.
type clientLogger struct {
	l *zap.Logger
}

var _ kgo.Logger = clientLogger{} //nolint:exhaustruct // only checks the type

// Level returns the least severe level that is logged.
func (clientLogger) Level() kgo.LogLevel {
	return kgo.LogLevelWarn
}

// Log writes one line. keyvals alternate between names and values.
func (c clientLogger) Log(level kgo.LogLevel, msg string, keyvals ...any) {
	fields := make([]zap.Field, 0, len(keyvals)/2)

	for i := 0; i+1 < len(keyvals); i += 2 {
		if name, ok := keyvals[i].(string); ok {
			fields = append(fields, zap.Any(name, keyvals[i+1]))
		}
	}

	if level == kgo.LogLevelError {
		c.l.Error("kafka client: "+msg, fields...)

		return
	}

	c.l.Warn("kafka client: "+msg, fields...)
}
