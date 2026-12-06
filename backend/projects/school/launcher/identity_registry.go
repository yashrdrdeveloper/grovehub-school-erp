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

// IdentityRegistryConfig is supplied by the consuming deployment, not a
// browser. An optional ResolveTenant override must authenticate the opaque proof or recover a
// previously authenticated server-side binding. Its output is only a signing
// target; Platform independently verifies the proof and Registry grant.
type IdentityRegistryConfig struct {
	Origin        *url.URL
	BrowserOrigin string
	ProjectID     string
	Audience      string
	Issuer        string
	Subject       string
	KeyID         string
	PrivateKey    ed25519.PrivateKey
	ResolveTenant func(context.Context, string) (string, error)
	Base          http.RoundTripper
}

func NewRegistryIdentityClient(config IdentityRegistryConfig) (*http.Client, error) {
	if utils.ValidateUUID(config.ProjectID) != nil {
		return nil, core.ErrWorkloadDenied
	}
	var client *http.Client
	if config.ResolveTenant == nil {
		config.ResolveTenant = func(ctx context.Context, proof string) (string, error) {
			return resolveAccessTenant(ctx, client, config.Origin, proof)
		}
	}
	client, err := core.NewWorkloadHTTPClient(&core.WorkloadTransport{
		Origin: config.Origin, Audience: config.Audience, Issuer: config.Issuer,
		Subject: config.Subject, KeyID: config.KeyID, PrivateKey: config.PrivateKey,
		Policy: registryIdentityPolicy(config),
		Base: platformhttp.ProofTransport{Base: identityTargetTransport{
			projectID: config.ProjectID, origin: config.BrowserOrigin, base: config.Base,
		}},
	})
	return client, err
}

func projectIdentityCapability(capability string) bool {
	switch capability {
	case "identity.auth.session.resolve", "identity.auth.login", "identity.auth.forgot", "identity.auth.refresh",
		"identity.auth.recovery.validate", "identity.auth.invitation.validate",
		"identity.auth.recovery.exchange", "identity.auth.invitation.exchange",
		"identity.auth.reset.status", "identity.auth.reset",
		"identity.auth.setup.status", "identity.auth.setup":
		return true
	default:
		return false
	}
}

func registryIdentityPolicy(config IdentityRegistryConfig) workloadPolicy {
	return func(r *http.Request) (core.WorkloadClaims, error) {
		claims, err := identityPolicy(r)
		if err != nil || len(claims.Scopes) != 1 || r.URL.ForceQuery {
			return core.WorkloadClaims{}, core.ErrWorkloadDenied
		}
		claims.TargetProjectID = config.ProjectID
		claims.RequestMethod = r.Method
		claims.RequestURI = r.URL.RequestURI()
		proof := platformhttp.IdentityProof(r.Context())
		if projectIdentityCapability(claims.Scopes[0]) {
			claims.TargetScope = "PROJECT"
			if claims.Scopes[0] == "identity.auth.login" || claims.Scopes[0] == "identity.auth.forgot" {
				if proof != "" {
					return core.WorkloadClaims{}, core.ErrWorkloadDenied
				}
			} else if proof == "" {
				return core.WorkloadClaims{}, core.ErrWorkloadDenied
			}
			return claims, nil
		}
		if proof == "" {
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
		claims.TargetTenantID = tenant
		return claims, nil
	}
}

// Core strips incoming headers before signing. This final adapter installs the
// configured selector for pre-session calls only, never a browser header.
type identityTargetTransport struct {
	projectID string
	origin    string
	base      http.RoundTripper
}

func (t identityTargetTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	claims, err := identityPolicy(r)
	if err != nil || len(claims.Scopes) != 1 {
		return nil, core.ErrWorkloadDenied
	}
	clone := r.Clone(r.Context())
	if t.origin != "" {
		clone.Header.Set("Origin", t.origin)
	}
	clone.Header.Del("X-GH-Project-ID")
	if projectIdentityCapability(claims.Scopes[0]) {
		clone.Header.Set("X-GH-Project-ID", t.projectID)
	}
	base := t.base
	if base == nil {
		base = http.DefaultTransport
	}
	return base.RoundTrip(clone)
}
