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

// Client evaluates permissions against the verified actor in ctx. The request
// body cannot choose an actor, role, tenant, or project identity.
type Client interface {
	Check(context.Context, CheckRequest) (CheckResponse, error)
}
