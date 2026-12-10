package protect

import "context"

// Operation keeps a tenant administrator invariant and mutation under the same authority lock.
type Operation interface {
	Run(context.Context, string, func(context.Context) error) error
}
