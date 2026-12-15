package impl

import (
	"context"
	"fmt"
	"io"
	"sort"
	"strings"

	commandconstants "grovehub/launcher/internal/src/operations/command/constants"
	"grovehub/launcher/internal/src/operations/command/registry"
	registryconstants "grovehub/launcher/internal/src/operations/command/registry/constants"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/command"
)

// @Service
type dispatcher struct {
	commands map[string]command.Command
}

func New(commands map[string]command.Command) registry.Registry {
	return &dispatcher{commands: commands}
}

func (r *dispatcher) Run(ctx context.Context, args []string, output, diagnostics io.Writer) int {
	if ctx == nil || ctx.Err() != nil {
		return commandconstants.ExitFailure
	}
	name := commandconstants.ServeCommandName
	if len(args) > 0 {
		name, args = args[0], args[1:]
	}

	strategy, ok := r.commands[name]
	if !ok || utils.IsNull(strategy) {
		names := make([]string, 0, len(r.commands))
		for name := range r.commands {
			names = append(names, name)
		}
		sort.Strings(names)
		_, _ = fmt.Fprintf(diagnostics, registryconstants.UsageFormat, strings.Join(names, commandconstants.CommandNamesSeparator))
		return commandconstants.ExitUsage
	}

	return strategy.Run(ctx, args, output, diagnostics)
}
