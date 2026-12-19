package contracts

import "context"

type Server interface {
	Run(context.Context) error
}
