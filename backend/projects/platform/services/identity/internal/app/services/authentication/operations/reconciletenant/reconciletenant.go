package reconciletenant

import "context"

// Worker owns a serial, resumable sweep over tenant sessions.
type Worker interface {
	Step(ctx context.Context) error
	Run(ctx context.Context)
}
