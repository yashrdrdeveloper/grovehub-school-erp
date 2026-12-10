package validate

import (
	"context"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"

	"grovehub/libs/core/utils"
	dto "grovehub/services/identity/internal/app/dto/approval"
	repo "grovehub/services/identity/internal/app/repository/approvalrequest"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/operations/delegation"
)

func Permissions(ctx context.Context, roles rolerepo.Repository, authorizer authorization.Service, tenantID string, intent dto.PermissionIntent) error {
	if utils.IsNull(ctx) || utils.IsNull(roles) || utils.IsNull(authorizer) {
		return authorization.ErrUnavailable
	}

	detail, err := roles.FindByID(ctx, tenantID, intent.RoleID)
	if err != nil {
		return err
	}
	if utils.IsNotEqual(detail.Role.Version, intent.Version) {
		return rolerepo.ErrVersionConflict
	}
	// Only the existing draft permission writer can eventually apply this
	// intent. Live role changes need a separate guarded execution primitive.
	if utils.IsNotEqual(detail.Role.Status, domainconstants.RoleInactive) {
		return rolerepo.ErrLiveRole
	}
	current, err := roles.Permissions(ctx, tenantID, intent.RoleID)
	if err != nil {
		return err
	}
	if utils.IsNotEqual(current.Version, intent.Version) {
		return rolerepo.ErrVersionConflict
	}
	effective, err := authorizer.Effective(ctx)
	if err != nil {
		return err
	}
	change, err := delegation.Preview(effective, current.Codes, intent.Codes)
	if err != nil {
		return err
	}
	if len(change.Added)+len(change.Removed) == 0 {
		return repo.ErrInvalid
	}
	return nil
}
