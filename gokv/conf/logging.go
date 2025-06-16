package conf

import (
	"log/slog"
	"os"
)

var (
	loglevel slog.Level = slog.LevelDebug

	Log *slog.Logger
)

func init() {

	// calculate the default loglevel
	switch NC.Log.Level {
	case "debug":
		loglevel = slog.LevelDebug
		break
	case "info":
		loglevel = slog.LevelInfo
		break
	case "warn":
		loglevel = slog.LevelWarn
		break
	default:
		loglevel = slog.LevelError
		break
	}

	handlerOpts := &slog.HandlerOptions{
		AddSource: true,
		Level:     loglevel,
	}

	switch NC.Log.Format {
	case "json":
		Log = slog.New(slog.NewJSONHandler(os.Stdout, handlerOpts))
	default:
		Log = slog.New(slog.NewTextHandler(os.Stdout, handlerOpts))
	}

	Log.Debug("initiated slog/logger", "level", NC.Log.Level, "format", NC.Log.Format)
}
