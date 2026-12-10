package provisionbootstrap

import (
	"context"
	corepipeline "grovehub/libs/core/pipeline"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/services/registry/internal/app/services/capability/operations/provisionbootstrap/flows"
	"grovehub/services/registry/internal/app/services/capability/operations/provisionbootstrap/strategies"
)

type ProvisionBootstrapOperation struct {
	strategy strategies.ProvisionBootstrapStrategy
}

func New(strategy strategies.ProvisionBootstrapStrategy) *ProvisionBootstrapOperation {
	return &ProvisionBootstrapOperation{strategy: strategy}
}

// @ChainOfResponsibility
func (operation *ProvisionBootstrapOperation) ProvisionBootstrap(ctx context.Context, definitions []platformbootstrap.CapabilityDefinition) error {
	flow := flows.ProvisionBootstrap{Definitions: definitions}
	_, _, err := corepipeline.RunService(ctx, &flow, operation.strategy.Validate, operation.strategy.Prepare, operation.strategy.Persist)
	return err
}
