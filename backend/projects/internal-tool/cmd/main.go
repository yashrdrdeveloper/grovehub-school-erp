package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/launcher"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := launcher.Run(ctx); err != nil {
		slog.Error("Internal Tool Launcher stopped with an error", "error", err)
		os.Exit(1)
	}
}
