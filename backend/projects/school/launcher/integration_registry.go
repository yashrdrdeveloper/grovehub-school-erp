package launcher

import (
	"context"
	"crypto/ed25519"
	"net/http"
	"net/url"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/internal/platformhttp"
	core "grovehub/libs/core/gateway"
	"grovehub/libs/core/utils"
)

// IntegrationRegistryConfig uses an independent workload credential. The
// resolver must authenticate the access proof through the Identity boundary.
type IntegrationRegistryConfig struct {
	Origin        *url.URL
	ProjectID     string
	Audience      string
	Issuer        string
	Subject       string
	KeyID         string
	PrivateKey    ed25519.PrivateKey
	ResolveTenant func(context.Context, string) (string, error)
	Base          http.RoundTripper
}

// NewRegistryIntegrationClient signs delegated tenant operations only.
// OAuth callbacks require a separately authorized project-scoped operation.
func NewRegistryIntegrationClient(config IntegrationRegistryConfig) (*http.Client, error) {
	if utils.ValidateUUID(config.ProjectID) != nil || config.ResolveTenant == nil {
		return nil, core.ErrWorkloadDenied
	}
	return core.NewWorkloadHTTPClient(&core.WorkloadTransport{
		Origin: config.Origin, Audience: config.Audience, Issuer: config.Issuer,
		Subject: config.Subject, KeyID: config.KeyID, PrivateKey: config.PrivateKey,
		Policy: registryIntegrationPolicy(config),
		Base:   platformhttp.ProofTransport{Base: config.Base},
	})
}

func registryIntegrationPolicy(config IntegrationRegistryConfig) workloadPolicy {
	return func(r *http.Request) (core.WorkloadClaims, error) {
		claims, err := businessPolicy(r, "integration.")
		if err != nil || len(claims.Scopes) != 1 || r.URL.ForceQuery || config.ResolveTenant == nil {
			return core.WorkloadClaims{}, core.ErrWorkloadDenied
		}
		proof := platformhttp.IdentityProof(r.Context())
		if proof == "" || r.Context().Err() != nil {
			return core.WorkloadClaims{}, core.ErrWorkloadDenied
		}
		tenant, err := config.ResolveTenant(r.Context(), proof)
		if err != nil {
			return core.WorkloadClaims{}, err
		}
		if utils.ValidateUUID(tenant) != nil || r.Context().Err() != nil {
			return core.WorkloadClaims{}, core.ErrWorkloadDenied
		}
		claims.TargetScope = "TENANT"
		claims.TargetProjectID = config.ProjectID
		claims.TargetTenantID = tenant
		claims.RequestMethod = r.Method
		claims.RequestURI = r.URL.RequestURI()
		return claims, nil
	}
}
