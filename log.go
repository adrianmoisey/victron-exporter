package main

import (
	"context"
	"log/slog"
	"os"
)

// levelFatal mirrors the old logrus fatal level so `-log.level 4` keeps working.
const levelFatal = slog.LevelError + 4

var (
	logLevelVar = new(slog.LevelVar)
	logger      = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: logLevelVar,
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == slog.LevelKey {
				if lvl, ok := a.Value.Any().(slog.Level); ok && lvl == levelFatal {
					a.Value = slog.StringValue("FATAL")
				}
			}

			return a
		},
	}))
)

func setLogLevel(logLevel int) {
	switch logLevel {
	case 0:
		logLevelVar.Set(slog.LevelDebug)
	case 1:
		logLevelVar.Set(slog.LevelInfo)
	case 2:
		logLevelVar.Set(slog.LevelWarn)
	case 3:
		logLevelVar.Set(slog.LevelError)
	case 4:
		logLevelVar.Set(levelFatal)
	}
}

func fatal(msg string, args ...any) {
	logger.Log(context.Background(), levelFatal, msg, args...)
	os.Exit(1)
}
