// Package routepolicy owns the Identity protected-route permission inventory.
package routepolicy

import "context"

// Authorizer is the route authorization contract used by runtime and services.
type Authorizer interface {
	Authorize(ctx context.Context, pattern string) error
}

// ExecutionGate guards operations that require recent, scoped authentication.
type ExecutionGate interface {
	Require(ctx context.Context) error
}
