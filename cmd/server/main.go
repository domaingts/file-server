package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/domaingts/file-server/internal/app"
)

func main() {
	application, err := app.New()
	if err != nil {
		slog.Error("initialize app", slog.Any("err", err))
		return
	}
	defer application.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := application.RunContext(ctx); err != nil {
		slog.Error("run app", slog.Any("err", err))
		os.Exit(1)
	}
}
