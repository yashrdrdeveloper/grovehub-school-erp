package impl

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"grovehub/libs/platform/scope"
	"grovehub/services/identity/client/projectcatalog"
	"grovehub/services/identity/internal/app/constants/permission"
	"grovehub/services/identity/internal/app/repository/authorization"
	authimpl "grovehub/services/identity/internal/app/repository/authorization/impl"
	"grovehub/services/identity/internal/app/repository/projectcatalog/constants"
	"grovehub/services/identity/internal/app/services/authorization/operations/evaluate"
	accountvalidator "grovehub/services/identity/internal/app/validators/accountrole"
)

func (r *provisioner) checkAdministrator(ctx context.Context, db *gorm.DB, request projectcatalog.ProvisionRequest) error {
	var version int64
	locked := db.Raw(constants.LockAdministrator, request.TenantID, request.AccountID).Scan(&version)
	if locked.Error != nil {
		return locked.Error
	}
	if locked.RowsAffected != 1 {
		return scope.ErrDenied
	}
	if version != request.AccountVersion {
		return projectcatalog.ErrConflict
	}
	snapshot, err := authimpl.New(r.db).LoadSnapshot(ctx, request.TenantID, request.AccountID)
	if errors.Is(err, authorization.ErrNotFound) {
		return scope.ErrDenied
	}
	if err != nil {
		return err
	}
	for _, code := range permission.AdministratorRecoveryCapabilities() {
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
	if counts.PrimaryCount != 1 || counts.SecondaryCount >= accountvalidator.MaxSecondaryRoles {
		return projectcatalog.ErrConflict
	}
	return nil
}
