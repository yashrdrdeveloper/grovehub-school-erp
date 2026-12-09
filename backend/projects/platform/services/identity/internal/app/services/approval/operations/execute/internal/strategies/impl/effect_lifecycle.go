package impl

import (
	"context"
	"encoding/json"

	"grovehub/libs/core/utils"
	kind "grovehub/services/identity/internal/app/constants/approval"
	dto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/services/approval/helpers"
	"grovehub/services/identity/internal/app/services/approval/operations/validate"
	"grovehub/services/identity/internal/app/services/security/principal"
)

func (strategy *Effect) prepareLifecycle(ctx context.Context, actor principal.Principal, request entity.ApprovalRequest) (func(context.Context) error, error) {
	var intent dto.LifecycleIntent
	if err := json.Unmarshal(request.Payload, &intent); err != nil {
		return nil, err
	}
	normalized := dto.CreateLifecycle{Type: request.RequestType, Intent: intent, Reason: request.Reason, IdempotencyKey: request.IdempotencyKey}
	code, _, _, err := helpers.BuildLifecycle(normalized)
	if err != nil {
		return nil, err
	}
	if err := strategy.authorizer.Require(ctx, code); err != nil {
		return nil, err
	}
	if err := validate.Target(ctx, strategy.accounts, strategy.roles, actor.TenantID, normalized); err != nil {
		return nil, err
	}
	intent = normalized.Intent
	if utils.IsEqual(request.RequestType, kind.AccountLifecycleChange) {
		return strategy.prepareAccountLifecycle(intent)
	}
	return strategy.prepareRoleLifecycle(ctx, actor, intent)
}
