package bootstrap

import "context"

type Bootstrap interface {
	Build(context.Context) (Runtime, error)
}

type Runtime interface {
	Start(context.Context, context.Context) error
	Serve(context.Context) error
	Ready(context.Context) error
	Close(context.Context) error
}
