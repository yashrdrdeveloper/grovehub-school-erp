package impl

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"math"
	"slices"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	coredb "grovehub/libs/core/database"
	coreid "grovehub/libs/core/id"
	"grovehub/services/identity/internal/app/constants/feature"
	"grovehub/services/identity/internal/app/constants/permission"
	authorityconstants "grovehub/services/identity/internal/app/repository/authority/constants"
	authorityimpl "grovehub/services/identity/internal/app/repository/authority/impl"
	"grovehub/services/identity/internal/app/repository/rbacprovision"
	"grovehub/services/identity/internal/app/repository/rbacprovision/constants"
	registryhelpers "grovehub/services/identity/internal/app/repository/registry/helpers"
	rolehelpers "grovehub/services/identity/internal/app/repository/role/helpers"
)

type repository struct{ db *gorm.DB }

func New(db *gorm.DB) rbacprovision.Repository { return &repository{db: db} }

func canonical(value string) bool {
	id, err := uuid.Parse(value)
	return err == nil && id != uuid.Nil && id.String() == value
}

func validate(m rbacprovision.Manifest, operator, digest string) error {
	_, err := hex.DecodeString(digest)
	if err != nil || len(digest) != 64 || digest != strings.ToLower(digest) ||
		!canonical(operator) || !canonical(m.TenantID) || len(m.Administrators) < 1 || len(m.Administrators) > 3 ||
		len(m.Permissions) < 1 || len(m.Permissions) > len(permission.Catalog()) {
		return rbacprovision.ErrInvalid
	}
	accounts := make(map[string]bool)
	for _, a := range m.Administrators {
		if !canonical(a.AccountID) || accounts[a.AccountID] || a.Version < 1 || a.Version == math.MaxInt64 {
			return rbacprovision.ErrInvalid
		}
		accounts[a.AccountID] = true
	}
	codes, valid := permission.DelegationSet(m.Permissions)
	if !valid {
		return rbacprovision.ErrInvalid
	}
	for _, code := range m.Permissions {
		if !permission.CanDelegateToTenant(code) {
			return rbacprovision.ErrInvalid
		}
	}
	for _, code := range permission.AdministratorRecoveryCapabilities() {
		if !codes[code] {
			return rbacprovision.ErrInvalid
		}
	}
	return nil
}

func (r *repository) Apply(ctx context.Context, m rbacprovision.Manifest, operator, digest string) (rbacprovision.Result, error) {
	if err := validate(m, operator, digest); err != nil {
		return rbacprovision.Result{}, err
	}
	if r.db == nil {
		return rbacprovision.Result{}, coredb.ErrMissingDatabase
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
		var existing bool
		if err := db.Raw(constants.Existing, m.TenantID, m.TenantID, m.TenantID).Scan(&existing).Error; err != nil {
			return err
		}
		if existing {
			return rbacprovision.ErrConflict
		}
		for _, a := range m.Administrators {
			var version int64
			row := db.Raw(constants.Account, m.TenantID, a.AccountID).Scan(&version)
			if row.Error != nil {
				return row.Error
			}
			if row.RowsAffected != 1 || version != a.Version {
				return rbacprovision.ErrConflict
			}
		}
		// Derive initial entitlements from the reviewed platform permission manifest.
		// Project permissions require their separate Registry-backed lifecycle.
		requiredFeatures := make(map[feature.Code]bool)
		for _, definition := range permission.Catalog() {
			if slices.Contains(m.Permissions, definition.Code) && definition.Feature != "" {
				requiredFeatures[definition.Feature] = true
			}
		}
		for _, definition := range feature.Catalog() {
			if !requiredFeatures[definition.Code] {
				continue
			}
			if _, err := registryhelpers.RegisterFeature(db, definition); err != nil {
				return err
			}
			if err := db.Exec(constants.ActivateFeature, definition.Code).Error; err != nil {
				return err
			}
			if err := db.Exec(constants.Entitlement, m.TenantID, definition.Code).Error; err != nil {
				return err
			}
			delete(requiredFeatures, definition.Code)
		}
		if len(requiredFeatures) != 0 {
			return rbacprovision.ErrInvalid
		}
		for _, definition := range permission.Catalog() {
			if !slices.Contains(m.Permissions, definition.Code) {
				continue
			}
			if _, err := registryhelpers.RegisterPermission(db, definition); err != nil {
				return err
			}
			if err := db.Exec(constants.ActivatePermission, definition.Code).Error; err != nil {
				return err
			}
		}
		ids, err := rolehelpers.ResolvePermissionIDs(db, m.Permissions)
		if err != nil {
			return err
		}
		roleID, err := coreid.NewUUIDv7()
		if err != nil {
			return err
		}
		if err := db.Exec(constants.Role, roleID, m.TenantID, operator, operator).Error; err != nil {
			return err
		}
		if err := db.Exec(constants.Persona, m.TenantID, roleID).Error; err != nil {
			return err
		}
		for _, id := range ids {
			if err := db.Exec(constants.Grant, m.TenantID, roleID, id, operator).Error; err != nil {
				return err
			}
		}
		for _, a := range m.Administrators {
			if err := db.Exec(constants.Assignment, m.TenantID, a.AccountID, roleID, operator).Error; err != nil {
				return err
			}
			update := db.Exec(constants.Advance, m.TenantID, a.AccountID, a.Version)
			if update.Error != nil {
				return update.Error
			}
			if update.RowsAffected != 1 {
				return rbacprovision.ErrConflict
			}
		}
		count, err := authorityimpl.NewAdministratorReader(r.db).Count(tx, m.TenantID)
		if err != nil {
			return err
		}
		if count != int64(len(m.Administrators)) {
			return rbacprovision.ErrInvalid
		}
		receiptID, err := coreid.NewUUIDv7()
		if err != nil {
			return err
		}
		result = rbacprovision.Result{ReceiptID: receiptID, RoleID: roleID, Administrators: len(m.Administrators), Permissions: len(ids)}
		payload, err := json.Marshal(result)
		if err != nil {
			return err
		}
		return db.Exec(constants.Receipt, receiptID, m.TenantID, operator, digest, string(payload)).Error
	})
	if err != nil {
		return rbacprovision.Result{}, err
	}
	return result, nil
}
