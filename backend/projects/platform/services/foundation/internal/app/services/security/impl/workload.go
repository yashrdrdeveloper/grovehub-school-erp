package impl

import (
	"context"
	"net/http"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/authorization"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/scope"
	"grovehub/services/foundation/internal/app/services/security"
)

type workloadVerifier struct{ authorization authorization.Verifier }

var _ security.WorkloadVerifier = (*workloadVerifier)(nil)

func NewWorkloadVerifier(verifier authorization.Verifier) security.WorkloadVerifier {
	return &workloadVerifier{authorization: verifier}
}

func (service *workloadVerifier) VerifyWorkload(ctx context.Context, request *http.Request, policy platformbootstrap.RoutePolicy) (context.Context, error) {
	if ctx == nil || ctx.Err() != nil || request == nil || request.URL == nil || utils.IsNull(service.authorization) ||
		policy.TargetScope != string(scope.Platform) || policy.Capability == "" {
		return nil, scope.ErrDenied
	}
	verified, err := authorization.AuthorizeHTTP(ctx, request, service.authorization, authorization.HTTPPolicy{
		Target: scope.Target{Level: scope.Platform}, Capability: policy.Capability,
	})
	if err != nil || verified == nil || verified.Err() != nil || ctx.Err() != nil {
		return nil, scope.ErrDenied
	}
	return verified, nil
}
