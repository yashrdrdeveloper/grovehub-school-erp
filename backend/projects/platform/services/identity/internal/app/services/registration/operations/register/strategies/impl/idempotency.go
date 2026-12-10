package impl

import (
	"context"
	"errors"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	dto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/repository/registrationreceipt"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/registration/operations/register/flows"
)

func (strategy *Registration) Idempotency(ctx context.Context, flow *flows.Register) corepipeline.Outcome[dto.CreateResult] {
	if utils.IsNull(ctx) || utils.IsNull(strategy) || utils.IsNull(flow) || utils.IsNull(strategy.receipts) {
		return corepipeline.Fail[dto.CreateResult](authorization.ErrUnavailable)
	}
	receipt, err := strategy.receipts.Find(ctx, flow.Actor.TenantID, flow.Actor.AccountID, flow.Key)
	if err == nil {
		if utils.IsNotEqual(receipt.Digest, flow.Digest) {
			return corepipeline.Fail[dto.CreateResult](registrationreceipt.ErrConflict)
		}
		return corepipeline.Return(pendingResult(receipt.AccountID, receipt.PersonGID, receipt.Email), false)
	}
	if !errors.Is(err, registrationreceipt.ErrNotFound) {
		return corepipeline.Fail[dto.CreateResult](err)
	}
	return corepipeline.Next[dto.CreateResult]()
}
