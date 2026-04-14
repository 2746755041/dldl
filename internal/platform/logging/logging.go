package logging

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
)

func New(level string) *slog.Logger {
	lvl := slog.LevelInfo
	switch strings.ToUpper(level) {
	case "DEBUG":
		lvl = slog.LevelDebug
	case "WARN":
		lvl = slog.LevelWarn
	case "ERROR":
		lvl = slog.LevelError
	}

	writer := io.Writer(os.Stdout)
	if path := strings.TrimSpace(os.Getenv("DLDL_LOG_FILE")); path != "" {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err == nil {
			if file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
				writer = io.MultiWriter(os.Stdout, file)
			}
		}
	}

	return slog.New(slog.NewTextHandler(writer, &slog.HandlerOptions{
		Level: lvl,
	}))
}
