package command

import "io"

import "context"

// @Mock
type Command interface {
	Run(ctx context.Context, args []string, output, diagnostics io.Writer) int
}
