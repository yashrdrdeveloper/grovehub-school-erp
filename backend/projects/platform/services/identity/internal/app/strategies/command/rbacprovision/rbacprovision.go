package rbacprovision

import (
	"context"
	"fmt"
	"io"

	"grovehub/libs/platform/command"
	cliconstants "grovehub/services/identity/internal/app/services/rbacprovision/operations/cli/constants"
	rbacprovisioncli "grovehub/services/identity/internal/app/services/rbacprovision/operations/cli/impl"
)

type Runner func(context.Context, []string, io.Writer, io.Writer) error

// @Strategy
type strategy struct {
	run Runner
}

func New() command.Command {
	return NewWithRunner(Runner(rbacprovisioncli.NewRunner(NewRuntime)))
}

func NewWithRunner(run Runner) command.Command {
	return &strategy{run: run}
}

func (s *strategy) Run(ctx context.Context, args []string, output, diagnostics io.Writer) int {
	if s.run == nil {
		_, _ = fmt.Fprintln(diagnostics, cliconstants.RunnerRequiredMessage)
		return 1
	}
	if err := s.run(ctx, args, output, diagnostics); err != nil {
		_, _ = fmt.Fprintln(diagnostics, cliconstants.DiagnosticPrefix, err)
		return 1
	}

	return 0
}
