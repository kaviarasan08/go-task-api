package logger

import (
	"log/slog"
	"os"
)

func New(isProduction bool) *slog.Logger {

	var handler slog.Handler

	options := &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}

	if isProduction {
		options.Level = slog.LevelInfo
		handler = slog.NewJSONHandler(os.Stdout, options)
	} else {
		handler = slog.NewTextHandler(os.Stdout, options)
	}

	return slog.New(handler)
}