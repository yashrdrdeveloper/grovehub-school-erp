package helpers

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"

	"grovehub/libs/core/utils"
	"grovehub/services/audit/internal/app/strategies/command/constants"
)

func Run(diagnostics io.Writer, prefix string, execute func() error) int {
	err := execute()
	if err == nil || errors.Is(err, flag.ErrHelp) {
		return constants.Success
	}

	if utils.IsEmpty(prefix) {
		_, _ = fmt.Fprintln(diagnostics, err)
	} else {
		_, _ = fmt.Fprintln(diagnostics, prefix, err)
	}

	return constants.Failure
}

// RunJSON parses arguments before opening the bounded execution context.
// It preserves the command's existing diagnostics and exit-code handling.
func RunJSON[O, R any](
	parent context.Context,
	args []string,
	output, diagnostics io.Writer,
	prefix string,
	parse func([]string, io.Writer) (O, error),
	execute func(context.Context, O) (R, error),
) int {
	return Run(diagnostics, prefix, func() error {
		options, err := parse(args, diagnostics)
		if err != nil {
			return err
		}

		if parent == nil {
			return context.Canceled
		}
		ctx, cancel := context.WithTimeout(parent, constants.Timeout)
		defer cancel()

		result, err := execute(ctx, options)
		if err != nil {
			return err
		}

		return json.NewEncoder(output).Encode(result)
	})
}
