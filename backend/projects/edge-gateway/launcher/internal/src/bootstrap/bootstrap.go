package bootstrap

import "context"

type Bootstrap interface {
	Run(context.Context) error
}
