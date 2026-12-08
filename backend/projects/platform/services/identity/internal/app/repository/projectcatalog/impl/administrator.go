package impl

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/services/identity/client/projectcatalog"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	authhelpers "grovehub/services/identity/internal/app/helpers/authorization"
	"grovehub/services/identity/internal/app/repository/authorization"
	"grovehub/services/identity/internal/app/repository/projectcatalog/constants"
	"grovehub/services/identity/internal/app/services/authorization/operations/evaluate"
	accountroleconstants "grovehub/services/identity/internal/app/validators/accountrole/constants"
)

func (r *provisioner) checkAdministrator(ctx context.Context, db *gorm.DB, request projectcatalog.ProvisionRequest) error {
	var version int64
	locked := db.Raw(constants.LockAdministrator, request.TenantID, request.AccountID).Scan(&version)
	if locked.Error != nil {
		return locked.Error
	}
	if utils.IsNotEqual(locked.RowsAffected, 1) {
		return scope.ErrDenied
	}
	if utils.IsNotEqual(version, request.AccountVersion) {
		return projectcatalog.ErrConflict
	}
	snapshot, err := r.authorization.LoadSnapshot(ctx, request.TenantID, request.AccountID)
	if errors.Is(err, authorization.ErrNotFound) {
		return scope.ErrDenied
	}
	if err != nil {
		return err
	}
	for _, code := range authhelpers.AdministratorRecoveryCapabilities() {
		if !evaluate.AllowedFor(request.AccountID, request.TenantID, code, snapshot) {
			return scope.ErrDenied
		}
	}
	var counts struct {
		PrimaryCount   int
		SecondaryCount int
	}
	if err := db.Raw(constants.AssignmentCounts, request.TenantID, request.AccountID).Scan(&counts).Error; err != nil {
		return err
	}
	if utils.IsNotEqual(counts.PrimaryCount, 1) || counts.SecondaryCount >= accountroleconstants.MaxSecondaryRoles {
		return projectcatalog.ErrConflict
	}
	return nil
}

// verifyDelegation checks the resulting effective permissions before commit.
func (r *provisioner) verifyDelegation(ctx context.Context, request projectcatalog.ProvisionRequest, codes []authconstants.PermissionCode) error {
	after, err := r.authorization.LoadSnapshot(ctx, request.TenantID, request.AccountID)
	if err != nil {
		return err
	}
	for _, code := range append(authhelpers.AdministratorRecoveryCapabilities(), codes...) {
		if !evaluate.AllowedFor(request.AccountID, request.TenantID, code, after) {
			return scope.ErrDenied
		}
	}
	return nil
}
