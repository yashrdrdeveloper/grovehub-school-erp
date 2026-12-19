package impl

import (
	"context"

	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	platformsession "grovehub/libs/platform/session"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	queries "grovehub/services/identity/internal/app/repository/account/constants/query"
)

type Repository struct {
	db *gorm.DB
}

var _ accountrepo.Repository = (*Repository)(nil)

func New(db *gorm.DB) accountrepo.Repository {
	return &Repository{db: db}
}

func NewVersionWriter(db *gorm.DB) accountrepo.VersionWriter { return &Repository{db: db} }

func NewAssignmentLocker(db *gorm.DB) accountrepo.AssignmentLocker { return &Repository{db: db} }

func NewTenantCounter(db *gorm.DB) accountrepo.TenantCounter { return &Repository{db: db} }

func NewTenantScopeReader(db *gorm.DB) accountrepo.TenantScopeReader { return &Repository{db: db} }

func NewProvisioningLocker(db *gorm.DB) accountrepo.ProvisioningLocker { return &Repository{db: db} }

func (repository *Repository) dbFor(ctx context.Context) *gorm.DB {
	return coredatabase.TransactionDB(ctx, repository.db)
}

func (repository *Repository) projection(ctx context.Context) *gorm.DB {
	if actor, ok := platformsession.PrincipalFrom(ctx); ok && actor.TenantID != "" {
		return repository.dbFor(ctx).Table(queries.MembershipAccountTable).
			Select(queries.MembershipProjection).Where("m.tenant_id = ?", actor.TenantID)
	}
	return repository.dbFor(ctx).Table(queries.AccountTable).Select(queries.AccountProjection)
}

func (repository *Repository) tenantProjection(ctx context.Context, tenantID string) *gorm.DB {
	return repository.dbFor(ctx).Table(queries.MembershipAccountTable).
		Select(queries.MembershipProjection).Where("m.tenant_id = ?", tenantID)
}

func (repository *Repository) available(ctx context.Context) bool {
	return utils.IsNotNull(ctx) && utils.IsNotNull(repository) && utils.IsNotNull(repository.db)
}

func (repository *Repository) AdvanceRoleAssignmentVersion(ctx context.Context, tenantID, accountID string, version int64) error {
	if !repository.available(ctx) {
		return coredatabase.ErrMissingDatabase
	}
	result := repository.dbFor(ctx).Exec(queries.AdvanceRoleAssignmentVersion, accountID, version, tenantID)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return accountrepo.ErrVersionConflict
	}
	return nil
}

func (repository *Repository) LockForRoleAssignment(ctx context.Context, tenantID, accountID string) error {
	if !repository.available(ctx) {
		return coredatabase.ErrMissingDatabase
	}
	var locked string
	result := repository.dbFor(ctx).Raw(queries.LockForRoleAssignment, tenantID, accountID).Scan(&locked)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return accountrepo.ErrNotFound
	}
	return nil
}

func (repository *Repository) CountByTenant(ctx context.Context, tenantID string) (int64, error) {
	if !repository.available(ctx) {
		return 0, coredatabase.ErrMissingDatabase
	}
	var count int64
	err := repository.dbFor(ctx).Raw(queries.CountByTenant, tenantID).Scan(&count).Error
	return count, err
}

func (repository *Repository) TenantIDs(ctx context.Context) ([]string, error) {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return nil, coredatabase.ErrMissingDatabase
	}
	var tenantIDs []string
	err := repository.dbFor(ctx).Raw(queries.TenantIDs).Scan(&tenantIDs).Error
	return tenantIDs, err
}

func (repository *Repository) LockProvisioningAccount(ctx context.Context, tenantID, accountID string) (int64, error) {
	if !repository.available(ctx) {
		return 0, coredatabase.ErrMissingDatabase
	}
	var version int64
	result := repository.dbFor(ctx).Raw(queries.LockProvisioningAccount, tenantID, accountID).Scan(&version)
	if result.Error != nil {
		return 0, result.Error
	}
	if result.RowsAffected != 1 {
		return 0, accountrepo.ErrNotFound
	}
	return version, nil
}
