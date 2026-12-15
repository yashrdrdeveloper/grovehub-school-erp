package impl

import (
	"context"
	"errors"
	"grovehub/libs/core/utils"
	integrationconstants "grovehub/services/integration/internal/app/constants"
	errorconstants "grovehub/services/integration/internal/app/constants/error"
	"net/http"
)

// VerifyWorkload authenticates the configured Gmail Pub/Sub push caller.
// Other restricted paths fail closed until an explicit workload strategy exists.
func (module *RouteVerifier) VerifyWorkload(ctx context.Context, request *http.Request) (context.Context, error) {
	if ctx == nil || ctx.Err() != nil || request == nil || request.URL == nil ||
		!module.webhookEnabled || utils.IsNull(module.webhookVerifier) ||
		request.Method != http.MethodPost ||
		request.URL.Path != integrationconstants.GmailWebhookPath || request.URL.RawPath != "" ||
		request.URL.RawQuery != "" || request.URL.ForceQuery ||
		len(request.Header.Values(integrationconstants.CookieHeader)) != 0 ||
		len(request.Header.Values(integrationconstants.IdentityProofHeader)) != 0 ||
		len(request.Header.Values(integrationconstants.ProjectIDHeader)) != 0 {
		return nil, errors.New(errorconstants.UnrecognizedRestrictedWorkloadMessage)
	}
	if err := module.webhookVerifier.Verify(ctx, request.Header.Get(integrationconstants.AuthorizationHeader)); err != nil {
		return nil, err
	}
	return ctx, nil
}
