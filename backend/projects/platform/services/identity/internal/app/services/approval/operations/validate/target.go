package validate

import (
	"context"

	kind "grovehub/services/identity/internal/app/constants/approval"
	dto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/entity"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	repo "grovehub/services/identity/internal/app/repository/approval"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	accounthelpers "grovehub/services/identity/internal/app/services/account/helpers"
)

func Target(ctx context.Context, accounts accountrepo.Reader, roles rolerepo.Repository, tenantID string, request dto.CreateLifecycle) error {
	switch request.Type {
	case kind.AccountLifecycleChange:
		account, err := accounts.FindByID(ctx, request.Intent.TargetID)
		if err != nil {
			return err
		}
		if account.TenantID == nil || *account.TenantID != tenantID {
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
		if (request.Intent.Action == "activate" && role.Role.Status != entity.RoleInactive) || (request.Intent.Action == "deactivate" && role.Role.Status != entity.RoleActive) {
			return rolerepo.ErrInvalidTransition
		}
		return nil
	default:
		return repo.ErrInvalid
	}
}
