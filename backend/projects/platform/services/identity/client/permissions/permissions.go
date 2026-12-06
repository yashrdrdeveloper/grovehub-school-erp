// Package permissions exposes Identity's scoped permission decision contract.
package permissions

import "context"

type CheckRequest struct {
	Permissions []string `json:"permissions"`
}

type Decision struct {
	Code    string `json:"code"`
	Allowed bool   `json:"allowed"`
}

type CheckResponse struct {
	Permissions []Decision `json:"permissions"`
}

type FeatureDefinition struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type PermissionDefinition struct {
	Code       string `json:"code"`
	Name       string `json:"name"`
	Feature    string `json:"feature,omitempty"`
	Delegation string `json:"delegation"`
}

// Registration contains definitions owned by one module. Registration only
// creates inactive catalog rows; activation, entitlements, and grants remain
// separate administrator-controlled operations.
type Registration struct {
	Module      string                 `json:"module"`
	Features    []FeatureDefinition    `json:"features"`
	Permissions []PermissionDefinition `json:"permissions"`
}

type RegistrationResult struct {
	FeaturesCreated    int `json:"featuresCreated"`
	PermissionsCreated int `json:"permissionsCreated"`
}

// Client evaluates permissions against the verified actor in ctx. The request
// body cannot choose an actor, role, tenant, or project identity.
type Client interface {
	Check(context.Context, CheckRequest) (CheckResponse, error)
}

// Registrar is injected only across trusted service bootstrap/accessor
// boundaries; Identity does not expose this operation on a browser route.
type Registrar interface {
	Register(context.Context, Registration) (RegistrationResult, error)
}
