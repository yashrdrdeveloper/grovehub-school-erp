package integration

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/url"

	"grovehub/launcher/internal/src/services/gateway/operations/workload/strategies/delegation"
	core "grovehub/libs/core/gateway"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/services/registry/client/authorization"
)

const (
	CallbackPattern    = "GET /integrations/restricted/connections/oauth/{provider}/callback"
	CallbackCapability = "integration.oauth.callback"
	ProjectHeader      = "X-GH-Project-ID"
)

// Callback authorizes the project workload, never a browser user. The
// Integration repository separately binds one-time state to that project.
// @Strategy
type Callback struct {
	registry authorization.Verifier
}

var _ core.WorkloadVerifier = (*Callback)(nil)

func NewCallback(registry authorization.Verifier) *Callback {
	return &Callback{registry: registry}
}

func (s *Callback) VerifyWorkload(ctx context.Context, r *http.Request) (context.Context, error) {
	if r == nil || r.URL == nil || r.Pattern != CallbackPattern || r.Method != http.MethodGet ||
		r.URL.RawPath != "" || r.URL.ForceQuery ||
		(r.URL.Path != "/integrations/restricted/connections/oauth/gmail/callback" &&
			r.URL.Path != "/integrations/restricted/connections/oauth/outlook/callback") {
		return nil, core.ErrWorkloadDenied
	}
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil || len(query) != 2 || len(query["code"]) != 1 || len(query["state"]) != 1 ||
		len(query.Get("code")) == 0 || len(query.Get("code")) > 4096 {
		return nil, core.ErrWorkloadDenied
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(query.Get("state"))
	if err != nil || len(raw) != 32 {
		return nil, core.ErrWorkloadDenied
	}
	project, ok := delegation.SingleSecret(r.Header.Values(ProjectHeader))
	if !ok || utils.ValidateUUID(project) != nil {
		return nil, core.ErrWorkloadDenied
	}
	target := scope.Target{Level: scope.Project, ProjectID: project}
	verified, err := authorization.AuthorizeHTTP(ctx, r, s.registry, authorization.HTTPPolicy{
		Target: target, Capability: CallbackCapability,
	})
	if err != nil {
		return nil, core.ErrWorkloadDenied
	}
	execution, err := scope.Require(verified, target, CallbackCapability)
	if err != nil || execution.CallerProjectID != project {
		return nil, core.ErrWorkloadDenied
	}
	r.Header.Del(ProjectHeader)
	return verified, nil
}
