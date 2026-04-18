package main

import (
	"log/slog"
	"os"

	"github.com/jnnkrdb/gokv/int/storage"
	"github.com/jnnkrdb/gokv/int/storage/cachestorage"
)

var (
	kvstore storage.Key
)

func main() {

	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level:     slog.LevelDebug,
		AddSource: true,
	})))

	slog.Debug("init")

	kvstore = cachestorage.New()

}
