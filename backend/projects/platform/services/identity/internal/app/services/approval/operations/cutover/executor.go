package cutover

import (
	"context"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/services/approval"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/operations/routepolicy"
)

type Executor struct {
	gate   routepolicy.ExecutionGate
	effect approval.Executor
}

var _ approval.Executor = (*Executor)(nil)

func Wrap(gate routepolicy.ExecutionGate, effect approval.Executor) approval.Executor {
	return &Executor{gate: gate, effect: effect}
}

func (executor *Executor) Execute(ctx context.Context, requestID string, version int64) (entity.ApprovalRequest, error) {
	if utils.IsNull(executor) {
		return entity.ApprovalRequest{}, authorization.ErrUnavailable
	}
	if utils.IsNull(executor.gate) {
		return entity.ApprovalRequest{}, authorization.ErrForbidden
	}
	if err := executor.gate.Require(ctx); err != nil {
		return entity.ApprovalRequest{}, err
	}
	if utils.IsNull(executor.effect) {
		return entity.ApprovalRequest{}, authorization.ErrUnavailable
	}
	return executor.effect.Execute(ctx, requestID, version)
}
