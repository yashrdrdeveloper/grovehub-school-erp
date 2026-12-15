package cli

import (
	"context"
	"io"

	"grovehub/services/identity/internal/app/services/approvalpolicy"
	"grovehub/services/identity/internal/app/services/rbacprovision"
)

type Runtime interface {
	CurrentDatabase(context.Context) (string, error)
	Bootstrap(context.Context, rbacprovision.Manifest, string, string) (rbacprovision.Result, error)
	Policies(context.Context, approvalpolicy.Manifest, string, string) (approvalpolicy.Receipt, error)
	Close() error
}

type RuntimeFactory func(context.Context, string) (Runtime, error)
type Runner func(ctx context.Context, args []string, output, diagnostics io.Writer) error
