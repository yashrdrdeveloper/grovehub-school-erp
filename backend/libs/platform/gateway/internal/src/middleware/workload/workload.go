package workload

import (
	"context"
	"net/http"

	"grovehub/libs/platform/bootstrap"
)

func Verify(ctx context.Context, request *http.Request, policy bootstrap.RoutePolicy, verifier func(context.Context, *http.Request, bootstrap.RoutePolicy) (context.Context, error)) (context.Context, bool) {
	if ctx == nil || ctx.Err() != nil || request == nil || verifier == nil {
		return nil, false
	}
	verified, err := verifier(ctx, request, policy)
	if err != nil || verified == nil || verified.Err() != nil || ctx.Err() != nil {
		return nil, false
	}
	return verified, true
}
