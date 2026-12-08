package rbacprovision

import (
	"fmt"
	"io"

	"grovehub/libs/platform/command"
	"grovehub/services/identity/internal/app/services/rbacprovision/operations/cli"
	cliconstants "grovehub/services/identity/internal/app/services/rbacprovision/operations/cli/constants"
)

type Runner func([]string, io.Writer, io.Writer) error

// @Strategy
type strategy struct {
	run Runner
}

func New() command.Command {
	return NewWithRunner(rbacprovisioncli.Run)
}

func NewWithRunner(run Runner) command.Command {
	return &strategy{run: run}
}

func (s *strategy) Run(args []string, output, diagnostics io.Writer) int {
	if err := s.run(args, output, diagnostics); err != nil {
		_, _ = fmt.Fprintln(diagnostics, cliconstants.DiagnosticPrefix, err)
		return 1
	}

	return 0
}
