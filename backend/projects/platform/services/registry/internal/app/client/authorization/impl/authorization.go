package impl

import (
	"crypto/ed25519"
	"net/http"
	"net/url"
	"strings"

	coregateway "grovehub/libs/core/gateway"
	"grovehub/libs/platform/scope"
	"grovehub/services/registry/internal/app/client/authorization"
	capability "grovehub/services/registry/internal/app/constants/authorization"
	validator "grovehub/services/registry/internal/app/validators/helpers"
)

// RemoteConfig is owned by the calling workload. Registry never receives
// its private key. Audience must match the destination deployment.
type RemoteConfig struct {
	Origin     string
	Audience   string
	Issuer     string
	Subject    string
	KeyID      string
	PrivateKey ed25519.PrivateKey
}

// NewRemoteHandler signs the exact Registry operation and scope for each
// generated client call. It grants no permissions: the remote Registry
// independently checks the credential against its current database grants.
func NewRemoteHandler(config authorization.RemoteConfig) (http.Handler, error) {
	origin, err := url.Parse(config.Origin)
	if err != nil {
		return nil, scope.ErrDenied
	}
	if validator.ValidateKeyID(config.KeyID) != nil ||
		validator.ValidateIdentifier(config.Issuer) != nil ||
		validator.ValidateIdentifier(config.Subject) != nil ||
		config.Audience == "" || strings.TrimSpace(config.Audience) != config.Audience {
		return nil, scope.ErrDenied
	}
	return coregateway.NewRemoteHandler(&coregateway.WorkloadTransport{
		Origin: origin, Audience: config.Audience, Issuer: config.Issuer,
		Subject: config.Subject, KeyID: config.KeyID, PrivateKey: config.PrivateKey,
		Policy: routeClaims,
	})
}

type routePolicy struct {
	method     string
	path       string
	capability string
	level      scope.Level
}

// These provider-owned policies describe outgoing credentials, not server-side
// authorization. Every controller still enforces its own independent policy.
var remotePolicies = [...]routePolicy{
	{http.MethodGet, "/registry/restricted/projects/{projectId}", capability.ProjectRead, scope.Project},
	{http.MethodPost, "/registry/restricted/projects", capability.ProjectCreate, scope.Platform},
	{http.MethodPatch, "/registry/restricted/projects/{projectId}/status", capability.ProjectStatus, scope.Project},
	{http.MethodGet, "/registry/restricted/projects/{projectId}/tenants/{tenantId}", capability.TenantRead, scope.Tenant},
	{http.MethodPost, "/registry/restricted/projects/{projectId}/tenants", capability.TenantCreate, scope.Project},
	{http.MethodPatch, "/registry/restricted/projects/{projectId}/tenants/{tenantId}/status", capability.TenantStatus, scope.Tenant},
	{http.MethodGet, "/registry/restricted/workloads/{workloadId}", capability.WorkloadRead, scope.Platform},
	{http.MethodPost, "/registry/restricted/workloads", capability.WorkloadCreate, scope.Platform},
	{http.MethodPatch, "/registry/restricted/workloads/{workloadId}/status", capability.WorkloadStatus, scope.Platform},
	{http.MethodPost, "/registry/restricted/workloads/{workloadId}/keys", capability.KeyRegister, scope.Platform},
	{http.MethodDelete, "/registry/restricted/workloads/{workloadId}/keys/{keyId}", capability.KeyRevoke, scope.Platform},
	{http.MethodPost, "/registry/restricted/workloads/{workloadId}/grants", capability.GrantCreate, scope.Platform},
	{http.MethodDelete, "/registry/restricted/workloads/{workloadId}/grants/{grantId}", capability.GrantRevoke, scope.Platform},
}

func routeClaims(r *http.Request) (coregateway.WorkloadClaims, error) {
	if r == nil || r.URL == nil || r.URL.RawPath != "" ||
		r.URL.RawQuery != "" || r.URL.ForceQuery || r.URL.Fragment != "" {
		return coregateway.WorkloadClaims{}, scope.ErrDenied
	}

	for _, policy := range remotePolicies {
		if r.Method != policy.method {
			continue
		}
		target, ok := matchRoute(policy, r.URL.Path)
		if !ok {
			continue
		}
		return coregateway.WorkloadClaims{
			Scopes:          []string{policy.capability},
			TargetScope:     string(target.Level),
			TargetProjectID: target.ProjectID,
			TargetTenantID:  target.TenantID,
			RequestMethod:   r.Method,
			RequestURI:      r.URL.RequestURI(),
		}, nil
	}
	return coregateway.WorkloadClaims{}, scope.ErrDenied
}

func matchRoute(policy routePolicy, path string) (scope.Target, bool) {
	pattern := strings.Split(policy.path, "/")
	actual := strings.Split(path, "/")
	target := scope.Target{Level: policy.level}
	if len(pattern) != len(actual) {
		return target, false
	}

	for index, segment := range pattern {
		value := actual[index]
		switch segment {
		case "{projectId}", "{tenantId}", "{workloadId}", "{grantId}":
			if validator.ValidateID(value) != nil {
				return target, false
			}
			if segment == "{projectId}" {
				target.ProjectID = value
			}
			if segment == "{tenantId}" {
				target.TenantID = value
			}
		case "{keyId}":
			if validator.ValidateKeyID(value) != nil {
				return target, false
			}
		default:
			if segment != value {
				return target, false
			}
		}
	}
	return target, scope.ValidateTarget(target) == nil
}
