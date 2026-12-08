// Package projectcatalog defines the Identity service's project catalog validation contract.
package projectcatalog

import (
	"context"

	"grovehub/services/identity/client/projectcatalog"
)

// Validator validates project catalog inputs and resolves trusted workload ownership.
type Validator interface {
	Owner(ctx context.Context) (string, error)
	OwnerFor(ctx context.Context, capability string) (string, error)
	Batch(projectID string, request projectcatalog.Request) (projectcatalog.Request, error)
	Activation(projectID string, request projectcatalog.ActivationRequest) (projectcatalog.ActivationRequest, error)
	Entitlement(projectID string, request projectcatalog.EntitlementRequest) (projectcatalog.EntitlementRequest, error)
	Provision(projectID string, request projectcatalog.ProvisionRequest) (projectcatalog.ProvisionRequest, error)
}
