package verify

import "context"

type VerifyOperation interface {
	Verify(context.Context, string, string) (bool, error)
}
