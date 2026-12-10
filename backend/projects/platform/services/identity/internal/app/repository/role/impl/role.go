package impl

import (
	"context"

	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/repository/role"
	queries "grovehub/services/identity/internal/app/repository/role/constants/query"
)

type Repository struct {
	db *gorm.DB
}

type detailRow struct {
	entity.Role `gorm:"embedded"`
	PersonaJSON string
}

var _ role.Repository = (*Repository)(nil)

func New(db *gorm.DB) role.Repository {
	return &Repository{db: db}
}

func NewProvisioningRepository(db *gorm.DB) role.ProvisioningRepository { return &Repository{db: db} }

func NewCandidateLocker(db *gorm.DB) role.CandidateLocker { return &Repository{db: db} }

func NewTenantCounter(db *gorm.DB) role.TenantCounter { return &Repository{db: db} }

func NewStateLocker(db *gorm.DB) role.StateLocker { return &Repository{db: db} }

func NewLifecycleWriter(db *gorm.DB) role.LifecycleWriter { return &Repository{db: db} }

func NewDraftPermissionVersionWriter(db *gorm.DB) role.DraftPermissionVersionWriter {
	return &Repository{db: db}
}

func (repository *Repository) available(ctx context.Context) bool {
	return utils.IsNotNull(ctx) && utils.IsNotNull(repository) && utils.IsNotNull(repository.db)
}

func (repository *Repository) LockCandidates(ctx context.Context, tenantID string, roleIDs []string) error {
	if !repository.available(ctx) {
		return coredatabase.ErrMissingDatabase
	}
	if len(roleIDs) == 0 {
		return nil
	}
	var locked []string
	return coredatabase.TransactionDB(ctx, repository.db).Raw(queries.LockCandidates, tenantID, roleIDs).Scan(&locked).Error
}

func (repository *Repository) CountByTenant(ctx context.Context, tenantID string) (int64, error) {
	if !repository.available(ctx) {
		return 0, coredatabase.ErrMissingDatabase
	}
	var count int64
	err := coredatabase.TransactionDB(ctx, repository.db).Raw(queries.CountByTenant, tenantID).Scan(&count).Error
	return count, err
}

func (repository *Repository) LockState(ctx context.Context, tenantID, roleID string) (role.State, error) {
	if !repository.available(ctx) {
		return role.State{}, coredatabase.ErrMissingDatabase
	}
	var state role.State
	result := coredatabase.TransactionDB(ctx, repository.db).Raw(queries.LockRole, tenantID, roleID).Scan(&state)
	if result.Error != nil {
		return role.State{}, result.Error
	}
	if result.RowsAffected != 1 {
		return role.State{}, role.ErrNotFound
	}
	return state, nil
}

func (repository *Repository) Transition(ctx context.Context, request role.Transition) error {
	if !repository.available(ctx) {
		return coredatabase.ErrMissingDatabase
	}
	result := coredatabase.TransactionDB(ctx, repository.db).Exec(queries.TransitionStatus, request.Status, request.ActorID, request.TenantID, request.RoleID, request.Version, request.Before)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return role.ErrVersionConflict
	}
	return nil
}

func (repository *Repository) AdvancePermissionVersion(ctx context.Context, update role.DraftPermissionUpdate) error {
	if !repository.available(ctx) {
		return coredatabase.ErrMissingDatabase
	}
	result := coredatabase.TransactionDB(ctx, repository.db).Exec(queries.AdvancePermissionVersion, update.ActorID, update.TenantID, update.RoleID, update.Version)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return role.ErrVersionConflict
	}
	return nil
}
