package impl

import (
	"context"

	"grovehub/libs/core/utils"
	lifecycle "grovehub/services/identity/internal/app/constants/domain"
	dto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/entity"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/operations/delegation"
	"grovehub/services/identity/internal/app/services/security/principal"
)

// prepareRoleLifecycle is read-only until its returned effect is invoked.
func (strategy *Effect) prepareRoleLifecycle(ctx context.Context, actor principal.Principal, intent dto.LifecycleIntent) (func(context.Context) error, error) {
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
		if !delegation.HoldsEffective(effective, grant) {
			return nil, authorization.ErrForbidden
		}
	}
	status := entity.RoleInactive
	if utils.IsEqual(intent.Action, lifecycle.Activate) {
		status = entity.RoleActive
	}
	return func(tx context.Context) error {
		_, err := strategy.effects.RoleLifecycle.Execute(tx, rolerepo.Transition{TenantID: actor.TenantID, ActorID: actor.AccountID, RoleID: intent.TargetID, Version: intent.Version, Status: status})
		return err
	}, nil
}
