package project

import "context"

type Operation interface {
	Execute(context.Context, string, []byte) error
}
