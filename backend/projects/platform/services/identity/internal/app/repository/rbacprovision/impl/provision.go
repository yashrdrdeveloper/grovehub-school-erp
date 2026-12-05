package impl

import (
	"context"

	"gorm.io/gorm"

	coredb "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/repository/authority"
	authorityconstants "grovehub/services/identity/internal/app/repository/authority/constants"
	"grovehub/services/identity/internal/app/repository/rbacprovision"
	"grovehub/services/identity/internal/app/repository/rbacprovision/constants"
	"grovehub/services/identity/internal/app/repository/rbacprovision/helpers"
	rolehelpers "grovehub/services/identity/internal/app/repository/role/helpers"
)

type repository struct {
	db             *gorm.DB
	administrators authority.AdministratorReader
}

var _ rbacprovision.Repository = (*repository)(nil)

func New(db *gorm.DB, administrators authority.AdministratorReader) rbacprovision.Repository {
	return &repository{db: db, administrators: administrators}
}

func (r *repository) Apply(ctx context.Context, m rbacprovision.Manifest, operator, digest string) (rbacprovision.Result, error) {
	if err := validate(m, operator, digest); err != nil {
		return rbacprovision.Result{}, err
	}
	if utils.IsNull(ctx) || utils.IsNull(r) || utils.IsNull(r.db) {
		return rbacprovision.Result{}, coredb.ErrMissingDatabase
	}
	if utils.IsNull(r.administrators) {
		return rbacprovision.Result{}, rbacprovision.ErrInvalid
	}
	if coredb.TransactionActive(ctx) {
		return rbacprovision.Result{}, rbacprovision.ErrConflict
	}
	var result rbacprovision.Result
	err := coredb.RunTransaction(ctx, r.db, func(tx context.Context) error {
		db := coredb.TransactionDB(tx, r.db)
		if err := db.Exec(authorityconstants.LockGlobalExclusive).Error; err != nil {
			return err
		}
		if err := db.Exec(constants.Lock).Error; err != nil {
			return err
		}
		if err := helpers.RequireUnprovisioned(db, m); err != nil {
			return err
		}
		if err := helpers.RegisterCatalog(db, m); err != nil {
			return err
		}
		ids, err := rolehelpers.ResolvePermissionIDs(db, m.Permissions)
		if err != nil {
			return err
		}
		roleID, err := helpers.CreateRole(db, m, operator, ids)
		if err != nil {
			return err
		}
		if err := helpers.AssignAdministrators(db, m, operator, roleID); err != nil {
			return err
		}
		count, err := r.administrators.Count(tx, m.TenantID)
		if err != nil {
			return err
		}
		if utils.IsNotEqual(count, int64(len(m.Administrators))) {
			return rbacprovision.ErrInvalid
		}
		result, err = helpers.WriteReceipt(db, m, operator, digest, roleID, len(ids))
		return err
	})
	if err != nil {
		return rbacprovision.Result{}, err
	}
	return result, nil
}
