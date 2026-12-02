package impl

import (
	"context"

	"encoding/json"

	dto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/repository/accountrole"
	"grovehub/services/identity/internal/app/services/approval/helpers"
	"grovehub/services/identity/internal/app/services/approval/operations/validate"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/principal"
)

func (executor *Executor) prepareAssignment(ctx context.Context, actor principal.Principal, request entity.ApprovalRequest) (func(context.Context) error, error) {
	if executor.effects.Assignment == nil || executor.service.assignments == nil {
		return nil, authorization.ErrUnavailable
	}
	var intent dto.AssignmentIntent
	if err := json.Unmarshal(request.Payload, &intent); err != nil {
		return nil, err
	}
	intent, err := helpers.NormalizeAssignment(intent)
	if err != nil {
		return nil, err
	}
	if err := validate.Assignment(ctx, executor.service.assignments, executor.service.authorizer, actor.TenantID, intent); err != nil {
		return nil, err
	}
	versions := make([]accountrole.RoleVersion, 0, len(intent.RoleVersions))
	for _, item := range intent.RoleVersions {
		versions = append(versions, accountrole.RoleVersion{RoleID: item.RoleID, Version: item.Version})
	}
	return func(tx context.Context) error {
		assignment, err := executor.effects.Assignment.Execute(tx, accountrole.Replacement{TenantID: actor.TenantID, ActorID: actor.AccountID, AccountID: intent.AccountID, Version: intent.Version, PrimaryRoleID: intent.PrimaryRoleID, SecondaryRoleIDs: intent.SecondaryRoleIDs, RoleVersions: versions})
		if err != nil {
			return err
		}
		if executor.effects.PendingInvitation != nil {
			return executor.effects.PendingInvitation.Queue(tx, actor.TenantID, assignment)
		}
		return nil
	}, nil
}
