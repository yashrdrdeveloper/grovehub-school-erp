package impl

import (
	"context"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"

	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/repository/authority"
	"grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/repository/role/constants"
	"grovehub/services/identity/internal/app/repository/role/helpers"
)

type LifecycleWriter struct {
	db     *gorm.DB
	reads  role.LifecycleReader
	locker authority.Locker
}

var _ role.LifecycleWriter = (*LifecycleWriter)(nil)

func NewLifecycleWriter(db *gorm.DB, locker authority.Locker, reads role.LifecycleReader) role.LifecycleWriter {
	return &LifecycleWriter{db: db, reads: reads, locker: locker}
}

func (writer *LifecycleWriter) Transition(ctx context.Context, request role.Transition) (role.Detail, error) {
	request, err := helpers.NormalizeTransition(request)
	if err != nil {
		return role.Detail{}, err
	}
	if utils.IsNull(ctx) || utils.IsNull(writer) || utils.IsNull(writer.db) {
		return role.Detail{}, coredatabase.ErrMissingDatabase
	}
	if utils.IsNull(writer.locker) || utils.IsNull(writer.reads) {
		return role.Detail{}, authority.ErrScopeRequired
	}
	var detail role.Detail
	err = writer.locker.Run(ctx, request.TenantID, func(tx context.Context) error {
		db := coredatabase.TransactionDB(tx, writer.db)
		var locked lockedRole
		result := db.Raw(constants.LockRole, request.TenantID, request.RoleID).Scan(&locked)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return role.ErrNotFound
		}
		if utils.IsNotEqual(locked.Version, request.Version) {
			return role.ErrVersionConflict
		}
		if utils.IsEqual(locked.Status, request.Status) || (utils.IsNotEqual(locked.Status, domainconstants.RoleActive) && utils.IsNotEqual(locked.Status, domainconstants.RoleInactive)) {
			return role.ErrInvalidTransition
		}
		var assigned int64
		if err := db.Raw(constants.CountAssignments, request.TenantID, request.RoleID).Scan(&assigned).Error; err != nil {
			return err
		}
		if assigned != 0 {
			return role.ErrAssigned
		}
		if utils.IsEqual(request.Status, domainconstants.RoleActive) {
			current, err := writer.reads.FindByID(tx, request.TenantID, request.RoleID)
			if err != nil {
				return err
			}
			grants, err := writer.reads.Permissions(tx, request.TenantID, request.RoleID)
			if err != nil {
				return err
			}
			if err := helpers.CheckTenantActivation(tx, db, current, grants.Codes); err != nil {
				return err
			}
		}
		result = db.Exec(constants.TransitionStatus, request.Status, request.ActorID, request.TenantID, request.RoleID, request.Version, locked.Status)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return role.ErrVersionConflict
		}
		var err error
		detail, err = writer.reads.FindByID(tx, request.TenantID, request.RoleID)
		return err
	})
	if err != nil {
		return role.Detail{}, err
	}
	return detail, nil
}
