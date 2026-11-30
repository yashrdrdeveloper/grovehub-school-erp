package launcher

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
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

// NewRegistryIntegrationClient signs delegated tenant operations and the
// independently authorized project-scoped OAuth callback.
func NewRegistryIntegrationClient(config IntegrationRegistryConfig) (*http.Client, error) {
	if utils.ValidateUUID(config.ProjectID) != nil || config.ResolveTenant == nil {
		return nil, core.ErrWorkloadDenied
	}
	return core.NewWorkloadHTTPClient(&core.WorkloadTransport{
		Origin: config.Origin, Audience: config.Audience, Issuer: config.Issuer,
		Subject: config.Subject, KeyID: config.KeyID, PrivateKey: config.PrivateKey,
		Policy: registryIntegrationPolicy(config),
		Base: platformhttp.ProofTransport{Base: integrationTargetTransport{
			projectID: config.ProjectID, base: config.Base,
		}},
	})
}

func registryIntegrationPolicy(config IntegrationRegistryConfig) workloadPolicy {
	return func(r *http.Request) (core.WorkloadClaims, error) {
		claims, err := integrationPolicy(r)
		if err != nil || len(claims.Scopes) != 1 || r.URL.ForceQuery || config.ResolveTenant == nil {
			return core.WorkloadClaims{}, core.ErrWorkloadDenied
		}
		proof := platformhttp.IdentityProof(r.Context())
		if claims.Scopes[0] == "integration.oauth.callback" {
			query, err := url.ParseQuery(r.URL.RawQuery)
			if err != nil || proof != "" || len(query.Get("code")) > 4096 {
				return core.WorkloadClaims{}, core.ErrWorkloadDenied
			}
			raw, err := base64.RawURLEncoding.Strict().DecodeString(query.Get("state"))
			if err != nil || len(raw) != 32 {
				return core.WorkloadClaims{}, core.ErrWorkloadDenied
			}
			claims.TargetScope = "PROJECT"
			claims.TargetProjectID = config.ProjectID
			claims.RequestMethod = r.Method
			claims.RequestURI = r.URL.RequestURI()
			return claims, nil
		}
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

type integrationTargetTransport struct {
	projectID string
	base http.RoundTripper
}

func (t integrationTargetTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	claims, err := integrationPolicy(r)
	if err != nil || len(claims.Scopes) != 1 {
		return nil, core.ErrWorkloadDenied
	}
	clone := r.Clone(r.Context())
	clone.Header.Del("X-GH-Project-ID")
	if claims.Scopes[0] == "integration.oauth.callback" {
		clone.Header.Set("X-GH-Project-ID", t.projectID)
	}
	base := t.base
	if base == nil {
		base = http.DefaultTransport
	}
	return base.RoundTrip(clone)
}
