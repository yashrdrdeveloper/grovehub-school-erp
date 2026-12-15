package bootstrap

import "context"

type Bootstrap interface {
	Build(context.Context) (Runtime, error)
}

// Runtime owns the application graph. Start precedes traffic acceptance.
type Runtime interface {
	Start(startup context.Context, workers context.Context) error
	Serve(context.Context) error
	Ready(context.Context) error
	Close(context.Context) error
}
