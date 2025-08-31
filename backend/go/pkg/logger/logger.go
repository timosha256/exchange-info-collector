package logger

import (
	"log/slog"
	"os"
	"strings"
)

type Logger struct {
	*slog.Logger
}

func New(env string) *Logger {
	var handler slog.Handler

	opts := &slog.HandlerOptions{
		Level:     getLogLevel(env),
		AddSource: env == "development",
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.SourceKey {
				source := a.Value.Any().(*slog.Source)
				parts := strings.Split(source.File, "/")
				source.File = parts[len(parts)-1]
			}
			return a
		},
	}

	switch env {
	case "development":
		handler = slog.NewTextHandler(os.Stdout, opts)
	default:
		handler = slog.NewJSONHandler(os.Stdout, opts)
	}

	return &Logger{slog.New(handler)}
}

func getLogLevel(env string) slog.Level {
	switch env {
	case "development":
		return slog.LevelDebug
	case "staging":
		return slog.LevelInfo
	default:
		return slog.LevelWarn
	}
}

func (l *Logger) WithFields(fields ...any) *Logger {
	return &Logger{l.Logger.With(fields...)}
}
