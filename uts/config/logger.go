package config

import (
	"io"
	"log/slog"
	"os"

	"gopkg.in/natefinch/lumberjack.v2"
)

func NewLogger() *slog.Logger {
	writer := &lumberjack.Logger{
		Filename:   "logs/app.log",
		MaxSize:    10,
		MaxBackups: 3,
		MaxAge:     28,
	}
	handler := slog.NewJSONHandler(io.MultiWriter(os.Stdout, writer), nil)
	return slog.New(handler)
}
