package logging

import (
	"log/slog"

	"github.com/vsilchenkov/logging"
)

type Logger interface {
	Debug(msg string, attrs ...slog.Attr)
	Info(msg string, attrs ...slog.Attr)
	Warn(msg string, attrs ...slog.Attr)
	Error(msg string, attrs ...slog.Attr)

	ErrorWithOp(msg string, err error, op string, attrs ...slog.Attr)

	// Вспомогательные методы для создания атрибутов
	Err(err error) slog.Attr
	Op(value string) slog.Attr
	Str(key, value string) slog.Attr
	Any(key string, value any) slog.Attr
}

func Initlogger(c *logging.Config, sConfig *logging.SentryConfig) Logger {
	return logging.Initlogger(c, sConfig)
}

func GetLogger() Logger {
	return logging.GetLogger()
}
