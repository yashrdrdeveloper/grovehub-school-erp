package integration

import (
	"context"
	"net/http"

	core "grovehub/libs/core/gateway"
	"grovehub/libs/platform/scope"
	"grovehub/services/registry/client/authorization"
)

const (
	CatalogPath       = "/integrations/restricted/providers"
	CatalogPattern    = "GET " + CatalogPath
	CatalogCapability = "internal.integration.catalog.read"
)

// Catalog authorizes only the independent, workload-only provider catalog.
// @Strategy
type Catalog struct {
	registry authorization.Verifier
}

var _ core.WorkloadVerifier = (*Catalog)(nil)

func NewCatalog(registry authorization.Verifier) *Catalog {
	return &Catalog{registry: registry}
}

func (s *Catalog) VerifyWorkload(ctx context.Context, r *http.Request) (context.Context, error) {
	if ctx == nil || ctx.Err() != nil || r == nil || r.URL == nil ||
		r.Pattern != CatalogPattern || r.Method != http.MethodGet ||
		r.URL.Path != CatalogPath || r.URL.RawPath != "" || r.URL.RawQuery != "" || r.URL.ForceQuery ||
		(r.Body != nil && r.Body != http.NoBody) || r.ContentLength != 0 || len(r.TransferEncoding) != 0 ||
		len(r.Header.Values(ProjectHeader)) != 0 ||
		len(r.Header.Values("X-GH-Identity-Proof")) != 0 || len(r.Header.Values("Cookie")) != 0 {
		return nil, core.ErrWorkloadDenied
	}
	target := scope.Target{Level: scope.Platform}
	verified, err := authorization.AuthorizeHTTP(ctx, r, s.registry, authorization.HTTPPolicy{
		Target: target, Capability: CatalogCapability,
	})
	if err != nil {
		return nil, core.ErrWorkloadDenied
	}
	execution, err := scope.Require(verified, target, CatalogCapability)
	if err != nil || execution.PrincipalType != scope.Workload {
		return nil, core.ErrWorkloadDenied
	}
	return verified, nil
}
