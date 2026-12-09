// Package projectcatalog defines the Identity service's project catalog validation contract.
package projectcatalog

import (
	"context"

	coreannotation "grovehub/libs/core/annotation"
	"grovehub/services/identity/client/projectcatalog"
)

type BatchInput struct {
	ProjectID string
	Request   projectcatalog.Request
}

type ActivationInput struct {
	ProjectID string
	Request   projectcatalog.ActivationRequest
}

type EntitlementInput struct {
	ProjectID string
	Request   projectcatalog.EntitlementRequest
}

type ProvisionInput struct {
	ProjectID string
	Request   projectcatalog.ProvisionRequest
}

// Validator validates project catalog inputs and resolves trusted workload ownership.
type Validator interface {
	Owner(ctx context.Context) (string, error)
	OwnerFor(ctx context.Context, capability string) (string, error)
	BatchRules() coreannotation.ValidationRules[BatchInput]
	ActivationRules() coreannotation.ValidationRules[ActivationInput]
	EntitlementRules() coreannotation.ValidationRules[EntitlementInput]
	ProvisionRules() coreannotation.ValidationRules[ProvisionInput]
}
