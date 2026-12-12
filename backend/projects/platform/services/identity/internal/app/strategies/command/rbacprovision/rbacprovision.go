package rbacprovision

import (
	"fmt"
	"io"

	"grovehub/libs/platform/command"
	rbacprovisionbootstrap "grovehub/services/identity/internal/app/bootstrap/rbacprovision"
	cliconstants "grovehub/services/identity/internal/app/services/rbacprovision/operations/cli/constants"
	rbacprovisioncli "grovehub/services/identity/internal/app/services/rbacprovision/operations/cli/impl"
)

type Runner func([]string, io.Writer, io.Writer) error

// @Strategy
type strategy struct {
	run Runner
}

func New() command.Command {
	return NewWithRunner(Runner(rbacprovisioncli.NewRunner(rbacprovisionbootstrap.NewRuntime)))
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
