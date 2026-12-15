package impl

import (
	"context"
	"io"
	"log/slog"

	launcherbootstrap "grovehub/launcher/internal/src/bootstrap/impl"
	"grovehub/launcher/internal/src/operations/command/registry"
)

func Execute(args []string, output, diagnostics io.Writer) int {
	return ExecuteContext(context.Background(), args, output, diagnostics)
}

func ExecuteContext(ctx context.Context, args []string, output, diagnostics io.Writer) int {
	return Dispatch(ctx, args, output, diagnostics, func() (registry.Registry, error) {
		return New(func(logger *slog.Logger) error {
			return launcherbootstrap.Run(ctx, launcherbootstrap.New(logger))
		})
	})
}
