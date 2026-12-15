package main

import (
	"context"
	"io"
	"os"
	"os/signal"
	"syscall"

	"grovehub/launcher"
)

func run(args []string, output, diagnostics io.Writer) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return launcher.ExecuteContext(ctx, args, output, diagnostics)
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
