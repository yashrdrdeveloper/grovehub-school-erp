package launcher

import (
	"context"
	"io"
	"log/slog"

	"gorm.io/gorm"

	"grovehub/launcher/internal/src/bootstrap"
	bootstrapimpl "grovehub/launcher/internal/src/bootstrap/impl"
	commandbootstrap "grovehub/launcher/internal/src/operations/command/bootstrap"
	"grovehub/launcher/internal/src/operations/command/registry"
)

func Run(logger *slog.Logger) error {
	return bootstrap.Run(bootstrapimpl.New(logger))
}

// Operator commands share the same Platform-owned database and logger setup.
func NewLogger(output io.Writer) (*slog.Logger, error) {
	return bootstrapimpl.NewLogger(output)
}

func NewPostgresDB(ctx context.Context) (*gorm.DB, error) {
	return bootstrapimpl.NewPostgresDB(ctx)
}

func NewAuditPostgresDB(ctx context.Context, shared *gorm.DB) (*gorm.DB, func(), error) {
	return bootstrapimpl.NewAuditPostgresDB(ctx, shared)
}

var ErrDatabaseURLRequired = bootstrapimpl.ErrDatabaseURLRequired

// Execute dispatches the requested operation without starting unrelated services.
func Execute(args []string, output, diagnostics io.Writer) int {
	return commandbootstrap.Dispatch(args, output, diagnostics, func() (registry.Registry, error) {
		return commandbootstrap.New(Run)
	})
}
