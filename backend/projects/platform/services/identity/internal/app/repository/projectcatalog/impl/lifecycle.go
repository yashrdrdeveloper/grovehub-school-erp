package impl

import (
	"context"

	"gorm.io/gorm"
	coredb "grovehub/libs/core/database"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	"grovehub/services/identity/client/projectcatalog"
	authority "grovehub/services/identity/internal/app/repository/authority/constants"
	authorityimpl "grovehub/services/identity/internal/app/repository/authority/impl"
	"grovehub/services/identity/internal/app/repository/projectcatalog/constants"
	"grovehub/services/identity/internal/app/services/projectcatalog/operations/prepare"
)

type lifecycle struct {
	db     *gorm.DB
	lookup session.TenantStateLookup
}

var _ projectcatalog.Lifecycle = (*lifecycle)(nil)

func NewLifecycle(db *gorm.DB, lookup session.TenantStateLookup) projectcatalog.Lifecycle {
	return &lifecycle{db: db, lookup: lookup}
}

// Activate never assigns a role or enables a tenant entitlement.
func (r *lifecycle) Activate(ctx context.Context, request projectcatalog.ActivationRequest) (projectcatalog.ActivationResult, error) {
	projectID, err := prepare.OwnerFor(ctx, projectcatalog.ActivationCapability)
	if err != nil {
		return projectcatalog.ActivationResult{}, err
	}
	batch, err := prepare.Activation(projectID, request)
	if err != nil {
		return projectcatalog.ActivationResult{}, err
	}
	if r.db == nil {
		return projectcatalog.ActivationResult{}, coredb.ErrMissingDatabase
	}
	if coredb.TransactionActive(ctx) {
		return projectcatalog.ActivationResult{}, scope.ErrDenied
	}
	var result projectcatalog.ActivationResult
	err = coredb.RunTransaction(ctx, r.db, func(tx context.Context) error {
		db := coredb.TransactionDB(tx, r.db)
		if err := db.Exec(authority.LockGlobalExclusive).Error; err != nil {
			return err
		}
		for _, code := range batch.Features {
			changed, err := activate(db, constants.ActivateFeature, constants.ActiveFeature, projectID, code)
			if err != nil {
				return err
			}
			result.FeaturesActivated += changed
		}
		for _, code := range batch.Permissions {
			changed, err := activate(db, constants.ActivatePermission, constants.ActivePermission, projectID, code)
			if err != nil {
				return err
			}
			result.PermissionsActivated += changed
		}
		return nil
	})
	if err != nil {
		return projectcatalog.ActivationResult{}, err
	}
	return result, nil
}

func activate(db *gorm.DB, update, read, projectID, code string) (int, error) {
	result := db.Exec(update, projectID, code)
	if result.Error != nil {
		return 0, result.Error
	}
	if _, err := activeID(db, read, projectID, code); err != nil {
		return 0, err
	}
	return int(result.RowsAffected), nil
}

func activeID(db *gorm.DB, query, projectID, code string) (string, error) {
	var id string
	result := db.Raw(query, projectID, code).Scan(&id)
	if result.Error != nil {
		return "", result.Error
	}
	if result.RowsAffected != 1 || id == "" {
		return "", projectcatalog.ErrConflict
	}
	return id, nil
}

// SetEntitlement is a separately authorized project provisioning operation.
// Registry ownership and active generation are resolved independently of input.
func (r *lifecycle) SetEntitlement(ctx context.Context, request projectcatalog.EntitlementRequest) (projectcatalog.EntitlementResult, error) {
	projectID, err := prepare.OwnerFor(ctx, projectcatalog.EntitlementCapability)
	if err != nil {
		return projectcatalog.EntitlementResult{}, err
	}
	request, err = prepare.Entitlement(projectID, request)
	if err != nil {
		return projectcatalog.EntitlementResult{}, err
	}
	if r.db == nil {
		return projectcatalog.EntitlementResult{}, coredb.ErrMissingDatabase
	}
	if r.lookup == nil {
		return projectcatalog.EntitlementResult{}, scope.ErrDenied
	}
	ctx = session.WithTenantStateLookup(ctx, r.lookup)
	state, err := session.ResolveTenantState(ctx, request.TenantID)
	if err != nil || !state.Active || state.ProjectID != projectID {
		return projectcatalog.EntitlementResult{}, scope.ErrDenied
	}
	var result projectcatalog.EntitlementResult
	err = authorityimpl.New(r.db).Run(ctx, request.TenantID, func(tx context.Context) error {
		current, err := session.ResolveTenantState(tx, request.TenantID)
		if err != nil || !current.Active || current.ProjectID != projectID || current.Generation != state.Generation {
			return scope.ErrDenied
		}
		db := coredb.TransactionDB(tx, r.db)
		id, err := activeID(db, constants.ActiveFeature, projectID, request.FeatureCode)
		if err != nil {
			return err
		}
		write := db.Exec(constants.SetEntitlement, request.TenantID, id, *request.Enabled)
		if write.Error != nil {
			return write.Error
		}
		result.Changed = write.RowsAffected == 1
		return nil
	})
	if err != nil {
		return projectcatalog.EntitlementResult{}, err
	}
	return result, nil
}
