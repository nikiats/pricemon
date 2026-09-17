package kafkalog

import (
	"fmt"
	"log/slog"

	"github.com/segmentio/kafka-go"
)

func Logger() kafka.Logger {
	return kafka.LoggerFunc(func(format string, args ...any) {
		slog.Debug("kafka: " + fmt.Sprintf(format, args...))
	})
}

func ErrorLogger() kafka.Logger {
	return kafka.LoggerFunc(func(format string, args ...any) {
		slog.Error("kafka: " + fmt.Sprintf(format, args...))
	})
}
