package registry

import (
	"context"
	"io"
)

// Registry dispatches an explicitly registered command.
type Registry interface {
	Run(ctx context.Context, args []string, output, diagnostics io.Writer) int
}
