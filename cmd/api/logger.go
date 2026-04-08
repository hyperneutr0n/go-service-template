package main

import (
	"io"
	"log/slog"
)

func NewLogger(platform string, output io.Writer) *slog.Logger {
	var handler slog.Handler
	if platform == "production" {
		handler = slog.NewJSONHandler(output, &slog.HandlerOptions{Level: slog.LevelInfo})
	} else {
		handler = slog.NewTextHandler(output, &slog.HandlerOptions{Level: slog.LevelDebug})
	}
	return slog.New(handler)
}
