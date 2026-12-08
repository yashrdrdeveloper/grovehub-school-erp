package impl

import (
	"context"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	"slices"

	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	authhelpers "grovehub/services/identity/internal/app/helpers/authorization"
	"grovehub/services/identity/internal/app/repository/authority"
	"grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/repository/role/constants"
	"grovehub/services/identity/internal/app/repository/role/helpers"
)

type DraftWriter struct {
	db     *gorm.DB
	locker authority.Locker
	reads  role.PermissionReader
}

var _ role.DraftPermissionWriter = (*DraftWriter)(nil)

func NewDraftWriter(db *gorm.DB, locker authority.Locker, reads role.PermissionReader) role.DraftPermissionWriter {
	return &DraftWriter{db: db, locker: locker, reads: reads}
}

type lockedRole struct {
	Status  domainconstants.RoleStatus
	Version int64
}

func (writer *DraftWriter) ReplaceDraftPermissions(ctx context.Context, update role.DraftPermissionUpdate) (role.PermissionSet, error) {
	update, err := helpers.NormalizePermissionUpdate(update)
	if err != nil {
		return role.PermissionSet{}, err
	}
	if utils.IsNull(ctx) || utils.IsNull(writer) || utils.IsNull(writer.db) {
		return role.PermissionSet{}, coredatabase.ErrMissingDatabase
	}
	if utils.IsNull(writer.locker) || utils.IsNull(writer.reads) {
		return role.PermissionSet{}, authority.ErrScopeRequired
	}
	var detail role.PermissionSet
	err = writer.locker.Run(ctx, update.TenantID, func(tx context.Context) error {
		db := coredatabase.TransactionDB(tx, writer.db)
		if err := checkDraft(db, update); err != nil {
			return err
		}
		current, err := writer.reads.Permissions(tx, update.TenantID, update.RoleID)
		if err != nil {
			return err
		}
		if _, valid := authhelpers.DelegationSet(current.Codes); !valid {
			return role.ErrInvalidPermissions
		}
		ids, err := helpers.ResolveTenantPermissionIDs(tx, db, update.TenantID, update.Codes)
		if err != nil {
			return err
		}
		if slices.Equal(current.Codes, update.Codes) {
			detail = current
			return nil
		}
		if err := replacePermissions(db, update, ids); err != nil {
			return err
		}
		detail, err = writer.reads.Permissions(tx, update.TenantID, update.RoleID)
		return err
	})
	if err != nil {
		return role.PermissionSet{}, err
	}
	return detail, nil
}

func checkDraft(db *gorm.DB, update role.DraftPermissionUpdate) error {
	var locked lockedRole
	result := db.Raw(constants.LockRole, update.TenantID, update.RoleID).Scan(&locked)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return role.ErrNotFound
	}
	if utils.IsNotEqual(locked.Version, update.Version) {
		return role.ErrVersionConflict
	}
	if utils.IsNotEqual(locked.Status, domainconstants.RoleInactive) {
		return role.ErrLiveRole
	}
	var count int64
	if err := db.Raw(constants.CountAssignments, update.TenantID, update.RoleID).Scan(&count).Error; err != nil {
		return err
	}
	if count != 0 {
		return role.ErrLiveRole
	}
	return nil
}

func replacePermissions(db *gorm.DB, update role.DraftPermissionUpdate, ids []string) error {
	if err := db.Exec(constants.DeletePermissions, update.TenantID, update.RoleID).Error; err != nil {
		return err
	}
	for _, id := range ids {
		if err := db.Exec(constants.InsertPermission, update.TenantID, update.RoleID, id, update.ActorID).Error; err != nil {
			return err
		}
	}
	result := db.Exec(constants.AdvancePermissionVersion, update.ActorID, update.TenantID, update.RoleID, update.Version)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return role.ErrVersionConflict
	}
	return nil
}
