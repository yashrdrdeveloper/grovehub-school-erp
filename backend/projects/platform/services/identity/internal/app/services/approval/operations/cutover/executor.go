package cutover

import (
	"context"

	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/services/approval"
	"grovehub/services/identity/internal/app/services/authorization"
)

type Executor struct {
	gate   *Gate
	effect approval.Executor
}

var _ approval.Executor = (*Executor)(nil)

func Wrap(gate *Gate, effect approval.Executor) approval.Executor {
	return &Executor{gate: gate, effect: effect}
}

func (executor *Executor) Execute(ctx context.Context, requestID string, version int64) (entity.ApprovalRequest, error) {
	if err := executor.gate.Require(ctx); err != nil {
		return entity.ApprovalRequest{}, err
	}
	if executor.effect == nil {
		return entity.ApprovalRequest{}, authorization.ErrUnavailable
	}
	return executor.effect.Execute(ctx, requestID, version)
}
