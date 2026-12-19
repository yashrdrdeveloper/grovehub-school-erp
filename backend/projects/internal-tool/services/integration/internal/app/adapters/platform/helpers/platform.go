// Package helpers contains shared Platform workload delegation helpers.
package helpers

import (
	"context"
	"crypto/ed25519"
	"errors"
	"net/http"
	"net/url"
	"strings"

	coregateway "grovehub/libs/core/gateway"
	corehttp "grovehub/libs/core/http"
	platformsession "grovehub/libs/platform/session"
)

type WorkloadConfig struct {
	Origin     string
	ProjectID  string
	KeyID      string
	Issuer     string
	Subject    string
	Audience   string
	PrivateKey ed25519.PrivateKey
}

type WorkloadPolicy func(*http.Request) (coregateway.WorkloadClaims, error)

var ErrProjectIDRequired = errors.New("Internal Tool Platform project ID is required")

func NewWorkloadHTTPClient(config WorkloadConfig, policy WorkloadPolicy) (*http.Client, error) {
	origin, err := url.Parse(strings.TrimSpace(config.Origin))
	if err != nil || origin == nil || origin.Host == "" || origin.User != nil || origin.RawQuery != "" || origin.Fragment != "" || (origin.Path != "" && origin.Path != "/") || policy == nil {
		return nil, coregateway.ErrWorkloadDenied
	}
	return coregateway.NewWorkloadHTTPClient(&coregateway.WorkloadTransport{
		Origin: origin, KeyID: config.KeyID, Issuer: config.Issuer,
		Subject: config.Subject, Audience: config.Audience,
		PrivateKey: config.PrivateKey, Policy: policy, Base: corehttp.NewTransport(nil),
	})
}

// DelegatedClaims derives a narrowly scoped Platform request from workload
// claims already verified at the Internal Tool boundary. It never reads identity or
// tenant values from request headers or bodies.
func DelegatedClaims(ctx context.Context, request *http.Request, capability, targetScope, projectID, tenantID string) (coregateway.WorkloadClaims, error) {
	claims, ok := coregateway.WorkloadFrom(ctx)
	verifiedPrincipal := false
	if !ok {
		principal, authenticated := platformsession.PrincipalFrom(ctx)
		if authenticated {
			claims = coregateway.WorkloadClaims{
				TenantID: principal.TenantID, ActorGID: principal.PersonGID, SessionID: principal.SessionID,
			}
			ok = true
			verifiedPrincipal = true
		}
	}
	if !ok || request == nil || request.URL == nil || strings.TrimSpace(capability) == "" || strings.TrimSpace(targetScope) == "" || (claims.ActorGID == "") != (claims.TenantID == "") {
		return coregateway.WorkloadClaims{}, coregateway.ErrWorkloadDenied
	}
	capabilityAllowed := verifiedPrincipal
	for _, scope := range claims.Scopes {
		if scope == capability {
			capabilityAllowed = true
			break
		}
	}
	if !capabilityAllowed {
		return coregateway.WorkloadClaims{}, coregateway.ErrWorkloadDenied
	}
	if targetScope == "TENANT" && tenantID == "" && claims.TenantID != "" {
		tenantID = claims.TenantID
	}
	return coregateway.WorkloadClaims{
		TargetScope:     targetScope,
		TargetProjectID: projectID,
		TargetTenantID:  tenantID,
		RequestMethod:   request.Method,
		RequestURI:      request.URL.RequestURI(),
		Scopes:          []string{capability},
		TenantID:        claims.TenantID,
		ActorGID:        claims.ActorGID,
		SessionID:       claims.SessionID,
	}, nil
}
