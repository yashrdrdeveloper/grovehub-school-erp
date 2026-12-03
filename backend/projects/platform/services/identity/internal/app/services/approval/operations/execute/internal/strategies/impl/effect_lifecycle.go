package impl

import (
	"context"
	"encoding/json"
	"slices"

	"grovehub/libs/core/utils"
	kind "grovehub/services/identity/internal/app/constants/approval"
	"grovehub/services/identity/internal/app/constants/permission"
	dto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/entity"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/services/account/operations/transition"
	"grovehub/services/identity/internal/app/services/approval/helpers"
	"grovehub/services/identity/internal/app/services/approval/operations/validate"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/principal"
)

func (strategy *Effect) prepareLifecycle(ctx context.Context, actor principal.Principal, request entity.ApprovalRequest) (func(context.Context) error, error) {
	var intent dto.LifecycleIntent
	if err := json.Unmarshal(request.Payload, &intent); err != nil {
		return nil, err
	}
	normalized, code, _, _, err := helpers.NormalizeLifecycle(dto.CreateLifecycle{Type: request.RequestType, Intent: intent, Reason: request.Reason, IdempotencyKey: request.IdempotencyKey})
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
		if utils.IsNull(strategy.effects.AccountLifecycle) {
			return nil, authorization.ErrUnavailable
		}
		return func(tx context.Context) error {
			_, err := strategy.effects.AccountLifecycle.Execute(tx, transition.Request{AccountID: intent.TargetID, Action: intent.Action, Version: intent.Version})
			return err
		}, nil
	}
	if utils.IsNull(strategy.effects.RoleLifecycle) {
		return nil, authorization.ErrUnavailable
	}
	grants, err := strategy.roles.Permissions(ctx, actor.TenantID, intent.TargetID)
	if err != nil {
		return nil, err
	}
	if utils.IsNotEqual(grants.Version, intent.Version) {
		return nil, rolerepo.ErrVersionConflict
	}
	effective, err := strategy.authorizer.Effective(ctx)
	if err != nil {
		return nil, err
	}
	for _, grant := range grants.Codes {
		if !permission.IsDelegationCandidate(grant) || !slices.Contains(effective, grant) {
			return nil, authorization.ErrForbidden
		}
	}
	status := entity.RoleInactive
	if utils.IsEqual(intent.Action, "activate") {
		status = entity.RoleActive
	}
	return func(tx context.Context) error {
		_, err := strategy.effects.RoleLifecycle.Execute(tx, rolerepo.Transition{TenantID: actor.TenantID, ActorID: actor.AccountID, RoleID: intent.TargetID, Version: intent.Version, Status: status})
		return err
	}, nil
}
