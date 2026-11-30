// Package projectcatalog exposes project-owned RBAC catalog registration.
package projectcatalog

import (
	"context"
	"errors"
)

const (
	Path = "/identity/restricted/capabilities/register"
	Capability = "identity.capabilities.register"
	MaxBatchSize = 100
)

var (
	ErrInvalid = errors.New("invalid project capability catalog")
	ErrConflict = errors.New("project capability definition conflicts with stored ownership or binding")
)

type Feature struct {
	Code string `json:"code"`
	Module string `json:"module"`
	Name string `json:"name"`
}

type Permission struct {
	Code string `json:"code"`
	Module string `json:"module"`
	Name string `json:"name"`
	FeatureCode string `json:"featureCode"`
}

// Request deliberately has no project identifier, active flag or grants.
type Request struct {
	Features []Feature `json:"features"`
	Permissions []Permission `json:"permissions"`
}

type Result struct {
	FeaturesCreated int `json:"featuresCreated"`
	PermissionsCreated int `json:"permissionsCreated"`
}

// Client is the trusted in-process contract; HTTP adapters must verify Registry credentials.
type Client interface {
	Register(context.Context, Request) (Result, error)
}

const (
	ActivationPath = "/identity/restricted/capabilities/activate"
	ActivationCapability = "identity.capabilities.activate"
	EntitlementPath = "/identity/restricted/capabilities/entitlements"
	EntitlementCapability = "identity.capabilities.entitlements"
)

type ActivationRequest struct {
	Features []string `json:"features"`
	Permissions []string `json:"permissions"`
}

type ActivationResult struct {
	FeaturesActivated int `json:"featuresActivated"`
	PermissionsActivated int `json:"permissionsActivated"`
}

type EntitlementRequest struct {
	TenantID string `json:"tenantId"`
	FeatureCode string `json:"featureCode"`
	Enabled *bool `json:"enabled"`
}

type EntitlementResult struct {
	Changed bool `json:"changed"`
}

type Lifecycle interface {
	Activate(context.Context, ActivationRequest) (ActivationResult, error)
	SetEntitlement(context.Context, EntitlementRequest) (EntitlementResult, error)
}
