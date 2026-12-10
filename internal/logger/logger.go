package logger

import (
	"io"
	"log/slog"
	"os"

	"gopkg.in/natefinch/lumberjack.v2"
)

func Init() *slog.Logger {

	fileWriter := &lumberjack.Logger{
		Filename:   "./log/server.log",
		MaxSize:    100,
		MaxBackups: 3,
		MaxAge:     30,
		LocalTime:  true,
		Compress:   true,
	}
	defer fileWriter.Close()

	multiWritter := io.MultiWriter(fileWriter, os.Stderr)

	handler := slog.NewJSONHandler(multiWritter, &slog.HandlerOptions{})

	log := slog.New(handler)
	return log
}
