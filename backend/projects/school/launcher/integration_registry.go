package launcher

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"
	"strings"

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

// schoolIntegrationConfig loads a dedicated deployment credential; the School
// Audit and Identity signing keys must never be reused for Integration.
func schoolIntegrationConfig(origin *url.URL, lookup func(string) string, auditKey, identityKey ed25519.PrivateKey) (IntegrationRegistryConfig, error) {
	var config IntegrationRegistryConfig
	if lookup == nil || origin == nil || origin.Hostname() == "" || origin.User != nil ||
		origin.Opaque != "" || origin.RawQuery != "" || origin.ForceQuery || origin.Fragment != "" ||
		origin.RawFragment != "" || origin.RawPath != "" || (origin.Path != "" && origin.Path != "/") ||
		(origin.Scheme != "https" && !(origin.Scheme == "http" && (origin.Hostname() == "127.0.0.1" || origin.Hostname() == "::1"))) {
		return config, errors.New("invalid Integration Platform origin")
	}
	const prefix = "SCHOOL_INTEGRATION_WORKLOAD_"
	config = IntegrationRegistryConfig{
		Origin: origin, ProjectID: lookup("SCHOOL_PLATFORM_PROJECT_ID"),
		Audience: lookup(prefix + "AUDIENCE"), Issuer: lookup(prefix + "ISSUER"),
		Subject: lookup(prefix + "SUBJECT"), KeyID: lookup(prefix + "KEY_ID"),
	}
	key, err := base64.RawURLEncoding.Strict().DecodeString(lookup(prefix + "PRIVATE_KEY"))
	if err != nil || len(key) != ed25519.PrivateKeySize ||
		!bytes.Equal(key, ed25519.NewKeyFromSeed(key[:ed25519.SeedSize])) ||
		len(auditKey) != ed25519.PrivateKeySize || len(identityKey) != ed25519.PrivateKeySize ||
		bytes.Equal(key[:ed25519.SeedSize], auditKey[:ed25519.SeedSize]) ||
		bytes.Equal(key[:ed25519.SeedSize], identityKey[:ed25519.SeedSize]) ||
		bytes.Equal(key[ed25519.SeedSize:], auditKey[ed25519.SeedSize:]) ||
		bytes.Equal(key[ed25519.SeedSize:], identityKey[ed25519.SeedSize:]) ||
		utils.ValidateUUID(config.ProjectID) != nil ||
		config.KeyID == "" || config.KeyID == lookup("SCHOOL_AUDIT_WORKLOAD_KEY_ID") ||
		config.KeyID == lookup("SCHOOL_IDENTITY_WORKLOAD_KEY_ID") ||
		config.Audience == "" || config.Issuer == "" || config.Subject == "" ||
		strings.TrimSpace(config.Audience) != config.Audience ||
		strings.TrimSpace(config.Issuer) != config.Issuer || strings.TrimSpace(config.Subject) != config.Subject ||
		strings.TrimSpace(config.KeyID) != config.KeyID ||
		(config.Issuer == lookup("SCHOOL_AUDIT_WORKLOAD_ISSUER") && config.Subject == lookup("SCHOOL_AUDIT_WORKLOAD_SUBJECT")) ||
		(config.Issuer == lookup("SCHOOL_IDENTITY_WORKLOAD_ISSUER") && config.Subject == lookup("SCHOOL_IDENTITY_WORKLOAD_SUBJECT")) {
		return IntegrationRegistryConfig{}, errors.New("invalid or reused Registry Integration workload credential")
	}
	config.PrivateKey = ed25519.PrivateKey(key)
	base := http.DefaultTransport.(*http.Transport).Clone()
	base.Proxy = nil
	config.Base = base
	return config, nil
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
