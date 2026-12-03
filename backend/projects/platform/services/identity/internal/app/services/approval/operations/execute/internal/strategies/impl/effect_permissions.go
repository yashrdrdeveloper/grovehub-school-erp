package impl

import (
	"context"
	"encoding/json"

	"grovehub/libs/core/utils"
	dto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/entity"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/services/approval/helpers"
	"grovehub/services/identity/internal/app/services/approval/operations/validate"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/principal"
)

func (strategy *Effect) preparePermissions(ctx context.Context, actor principal.Principal, request entity.ApprovalRequest) (func(context.Context) error, error) {
	if utils.IsNull(strategy.effects.Permissions) {
		return nil, authorization.ErrUnavailable
	}
	var intent dto.PermissionIntent
	if err := json.Unmarshal(request.Payload, &intent); err != nil {
		return nil, err
	}
	intent, err := helpers.NormalizePermissions(intent)
	if err != nil {
		return nil, err
	}
	if err := validate.Permissions(ctx, strategy.roles, strategy.authorizer, actor.TenantID, intent); err != nil {
		return nil, err
	}
	return func(tx context.Context) error {
		_, err := strategy.effects.Permissions.ReplaceDraftPermissions(tx, rolerepo.DraftPermissionUpdate{TenantID: actor.TenantID, ActorID: actor.AccountID, RoleID: intent.RoleID, Version: intent.Version, Codes: intent.Codes})
		return err
	}, nil
}
