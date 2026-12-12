package verify

import (
	"context"
	coreauthorization "grovehub/libs/platform/authorization"
)

type VerifyOperation interface {
	Verify(ctx context.Context, request coreauthorization.Request) (context.Context, error)
}
