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

type AuditRegistryConfig struct {
	Origin *url.URL
	ProjectID, Audience, Issuer, Subject, KeyID string
	PrivateKey ed25519.PrivateKey
	ResolveTenant func(context.Context, string) (string, error)
	Base http.RoundTripper
}

func schoolAuditConfig(origin *url.URL, lookup func(string) string, identityKey ed25519.PrivateKey) (AuditRegistryConfig, error) {
	if lookup == nil || origin == nil || origin.Hostname() == "" || origin.User != nil ||
		origin.Opaque != "" || origin.RawQuery != "" || origin.ForceQuery || origin.Fragment != "" ||
		origin.RawFragment != "" || origin.RawPath != "" || (origin.Path != "" && origin.Path != "/") ||
		(origin.Scheme != "https" && !(origin.Scheme == "http" && (origin.Hostname() == "127.0.0.1" || origin.Hostname() == "::1"))) {
		return AuditRegistryConfig{}, errors.New("invalid Audit Platform origin")
	}
	const prefix = "SCHOOL_AUDIT_WORKLOAD_"
	c := AuditRegistryConfig{
		Origin: origin, ProjectID: lookup("SCHOOL_PLATFORM_PROJECT_ID"),
		Audience: lookup(prefix+"AUDIENCE"), Issuer: lookup(prefix+"ISSUER"),
		Subject: lookup(prefix+"SUBJECT"), KeyID: lookup(prefix+"KEY_ID"),
	}
	key, err := base64.RawURLEncoding.Strict().DecodeString(lookup(prefix+"PRIVATE_KEY"))
	if err != nil || len(key) != ed25519.PrivateKeySize || len(identityKey) != ed25519.PrivateKeySize ||
		!bytes.Equal(key, ed25519.NewKeyFromSeed(key[:ed25519.SeedSize])) ||
		bytes.Equal(key[:ed25519.SeedSize], identityKey[:ed25519.SeedSize]) ||
		bytes.Equal(key[ed25519.SeedSize:], identityKey[ed25519.SeedSize:]) ||
		utils.ValidateUUID(c.ProjectID) != nil ||
		c.KeyID == lookup("SCHOOL_IDENTITY_WORKLOAD_KEY_ID") ||
		(c.Issuer == lookup("SCHOOL_IDENTITY_WORKLOAD_ISSUER") && c.Subject == lookup("SCHOOL_IDENTITY_WORKLOAD_SUBJECT")) {
		return AuditRegistryConfig{}, errors.New("invalid or reused Registry Audit credential")
	}
	for _, v := range []string{c.Audience,c.Issuer,c.Subject,c.KeyID} {
		if v == "" || strings.TrimSpace(v) != v { return AuditRegistryConfig{}, errors.New("incomplete Registry Audit credential") }
	}
	c.PrivateKey = ed25519.PrivateKey(key)
	base := http.DefaultTransport.(*http.Transport).Clone()
	base.Proxy = nil
	c.Base = base
	return c,nil
}

func NewRegistryAuditClient(c AuditRegistryConfig) (*http.Client,error) {
	if utils.ValidateUUID(c.ProjectID) != nil || c.ResolveTenant == nil {
		return nil,core.ErrWorkloadDenied
	}
	return core.NewWorkloadHTTPClient(&core.WorkloadTransport{
		Origin:c.Origin, Audience:c.Audience, Issuer:c.Issuer, Subject:c.Subject,
		KeyID:c.KeyID, PrivateKey:c.PrivateKey, Policy:registryAuditPolicy(c),
		Base:platformhttp.ProofTransport{Base:c.Base},
	})
}

func registryAuditPolicy(c AuditRegistryConfig) workloadPolicy {
	return func(r *http.Request)(core.WorkloadClaims,error) {
		if r == nil || r.URL == nil || r.Method != http.MethodPost || r.URL.Path != "/audit/restricted/search" ||
			r.URL.RawQuery != "" || r.URL.ForceQuery || r.URL.RawPath != "" || r.URL.Fragment != "" ||
			r.Context().Err() != nil || c.ResolveTenant == nil {
			return core.WorkloadClaims{},core.ErrWorkloadDenied
		}
		proof := platformhttp.IdentityProof(r.Context())
		if proof == "" { return core.WorkloadClaims{},core.ErrWorkloadDenied }
		tenant,err := c.ResolveTenant(r.Context(),proof)
		if err != nil { return core.WorkloadClaims{},err }
		if utils.ValidateUUID(tenant) != nil || r.Context().Err() != nil {
			return core.WorkloadClaims{},core.ErrWorkloadDenied
		}
		return core.WorkloadClaims{Scopes:[]string{"audit.search"},TargetScope:"TENANT",
			TargetProjectID:c.ProjectID,TargetTenantID:tenant,RequestMethod:r.Method,RequestURI:r.URL.RequestURI()},nil
	}
}
