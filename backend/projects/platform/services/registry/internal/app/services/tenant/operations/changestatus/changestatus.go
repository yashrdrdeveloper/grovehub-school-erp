package changestatus

import (
	"context"
	corepipeline "grovehub/libs/core/pipeline"
	dto "grovehub/services/registry/internal/app/dto/tenant"
	"grovehub/services/registry/internal/app/entity"
	"grovehub/services/registry/internal/app/services/tenant/operations/changestatus/flows"
	"grovehub/services/registry/internal/app/services/tenant/operations/changestatus/strategies"
)

type ChangeStatusOperation struct {
	strategy strategies.ChangeStatusStrategy
}

func New(strategy strategies.ChangeStatusStrategy) *ChangeStatusOperation {
	return &ChangeStatusOperation{strategy: strategy}
}

// @ChainOfResponsibility
func (operation *ChangeStatusOperation) ChangeStatus(ctx context.Context, projectID, tenantID string, input dto.StatusInput) (entity.Tenant, error) {
	flow := flows.ChangeStatus{ProjectID: projectID, TenantID: tenantID, Input: input}
	result, _, err := corepipeline.RunService(ctx, &flow, operation.strategy.Validate, operation.strategy.Authorize, operation.strategy.Persist)
	return result, err
}
