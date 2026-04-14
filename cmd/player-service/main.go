package main

import (
	"log/slog"
	"os"
	"time"

	"dldlserver/internal/platform/config"
	"dldlserver/internal/platform/lifecycle"
	"dldlserver/internal/platform/logging"
)

func main() {
	runService("player-service")
}

func runService(name string) {
	cfg := config.Load()
	cfg.ServiceName = name
	logger := logging.New(cfg.LogLevel)
	ctx, cancel := lifecycle.Context()
	defer cancel()

	logger.Info("service started", "name", name)
	<-ctx.Done()
	logger.Log(ctx, slog.LevelInfo, "service stopping", "name", name, "time", time.Now().UnixMilli())
	os.Exit(0)
}
