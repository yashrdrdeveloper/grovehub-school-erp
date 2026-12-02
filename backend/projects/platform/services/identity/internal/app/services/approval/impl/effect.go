package impl

import (
	"context"

	kind "grovehub/services/identity/internal/app/constants/approval"
	"grovehub/services/identity/internal/app/entity"
	repo "grovehub/services/identity/internal/app/repository/approval"
	"grovehub/services/identity/internal/app/services/security/principal"
)

func (executor *Executor) prepare(ctx context.Context, actor principal.Principal, request entity.ApprovalRequest) (func(context.Context) error, error) {
	switch request.RequestType {
	case kind.AccountLifecycleChange, kind.RoleLifecycleChange:
		return executor.prepareLifecycle(ctx, actor, request)
	case kind.RolePermissionChange:
		return executor.preparePermissions(ctx, actor, request)
	case kind.RoleAssignmentChange:
		return executor.prepareAssignment(ctx, actor, request)
	default:
		return nil, repo.ErrInvalid
	}
}
