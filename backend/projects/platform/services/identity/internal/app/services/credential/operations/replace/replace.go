package replace

import "context"

type ReplaceOperation interface {
	Replace(context.Context, string, string) error
}
