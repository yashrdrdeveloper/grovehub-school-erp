package impl

import (
	"context"
	coreerrors "grovehub/libs/core/errors"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	errorcodes "grovehub/services/registry/internal/app/constants/error"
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
	if utils.IsNull(operation) || utils.IsNull(operation.strategy) {
		return coreerrors.NewError(errorcodes.Unavailable)
	}
	flow := flows.ProvisionBootstrap{Definitions: definitions}
	_, _, err := corepipeline.RunService(ctx, &flow, operation.strategy.Validate, operation.strategy.Prepare, operation.strategy.Persist)
	return err
}
