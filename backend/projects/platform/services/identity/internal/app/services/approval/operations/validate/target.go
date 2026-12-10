package validate

import (
	"context"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"

	"grovehub/libs/core/utils"
	kind "grovehub/services/identity/internal/app/constants/approval"
	dto "grovehub/services/identity/internal/app/dto/approval"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	repo "grovehub/services/identity/internal/app/repository/approvalrequest"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	accounthelpers "grovehub/services/identity/internal/app/services/account/helpers"
	"grovehub/services/identity/internal/app/services/authorization"
)

func Target(ctx context.Context, accounts accountrepo.Reader, roles rolerepo.Repository, tenantID string, request dto.CreateLifecycle) error {
	if utils.IsNull(ctx) || utils.IsNull(accounts) || utils.IsNull(roles) {
		return authorization.ErrUnavailable
	}

	switch request.Type {
	case kind.AccountLifecycleChange:
		account, err := accounts.FindByID(ctx, request.Intent.TargetID)
		if err != nil {
			return err
		}
		if utils.IsNull(account.TenantID) || utils.IsNotEqual(*account.TenantID, tenantID) {
			return accountrepo.ErrNotFound
		}
		if account.Version != request.Intent.Version {
			return accountrepo.ErrVersionConflict
		}
		_, err = accounthelpers.NextStatus(account.Status, request.Intent.Action)
		return err
	case kind.RoleLifecycleChange:
		role, err := roles.FindByID(ctx, tenantID, request.Intent.TargetID)
		if err != nil {
			return err
		}
		if role.Role.Version != request.Intent.Version {
			return rolerepo.ErrVersionConflict
		}
		if (request.Intent.Action == "activate" && role.Role.Status != domainconstants.RoleInactive) || (request.Intent.Action == "deactivate" && role.Role.Status != domainconstants.RoleActive) {
			return rolerepo.ErrInvalidTransition
		}
		return nil
	default:
		return repo.ErrInvalid
	}
}
