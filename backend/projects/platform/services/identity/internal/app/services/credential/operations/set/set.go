package set

import "context"

type SetOperation interface {
	Set(context.Context, string, string) error
}
