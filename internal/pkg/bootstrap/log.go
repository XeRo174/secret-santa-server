package bootstrap

import (
	"gopkg.in/natefinch/lumberjack.v2"
	"io"
	"log/slog"
	"os"
)

var logWriter *lumberjack.Logger

func SetupLogger(logName string, isProduction bool) *slog.Logger {
	writer := &lumberjack.Logger{
		Filename:   logName,
		MaxSize:    50,
		MaxAge:     30,
		MaxBackups: 7,
		LocalTime:  true,
		Compress:   true,
	}
	output := io.MultiWriter(writer, os.Stdout)
	level := slog.LevelDebug
	if isProduction {
		level = slog.LevelInfo
	}

	handler := slog.NewTextHandler(output, &slog.HandlerOptions{
		Level: level,
	})
	logger := slog.New(handler)
	slog.SetDefault(logger)
	logger.Info("-------------------")
	logger.Info("Сервер начал работу")
	logger.Info("-------------------")

	return logger
}
func GetLogWriter() io.Writer {
	return logWriter
}
