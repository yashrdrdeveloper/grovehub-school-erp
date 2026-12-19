package impl

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	coredatabase "grovehub/libs/core/database"
	status "grovehub/services/registry/internal/app/constants/domain"
	"grovehub/services/registry/internal/app/entity"
	"grovehub/services/registry/internal/app/repository/constants"
	"grovehub/services/registry/internal/app/repository/helpers"
	"grovehub/services/registry/internal/app/repository/tenant"
	queries "grovehub/services/registry/internal/app/repository/tenant/constants/query"
)

type TenantRepository struct {
	db *gorm.DB
}

var _ tenant.TenantRepository = (*TenantRepository)(nil)

func NewTenantRepository(db *gorm.DB) tenant.TenantRepository {
	return &TenantRepository{db: db}
}

func (r *TenantRepository) ListAll(ctx context.Context) ([]entity.Tenant, error) {
	var values []entity.Tenant
	err := coredatabase.TransactionDB(ctx, r.db).Raw(queries.ListAll).Scan(&values).Error
	return values, err
}

func (r *TenantRepository) Find(ctx context.Context, projectID, tenantID string) (entity.Tenant, error) {
	var result entity.Tenant
	err := coredatabase.TransactionDB(ctx, r.db).Where(queries.FindByID, projectID, tenantID).Take(&result).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return entity.Tenant{}, constants.ErrNotFound
	}
	if err != nil {
		return entity.Tenant{}, err
	}

	return result, nil
}

func (r *TenantRepository) Create(ctx context.Context, value entity.Tenant) (entity.Tenant, error) {
	// The immutable project/reference pair is the provisioning identity.
	// Never overwrite an existing tenant's UUID, status, version or generation.
	db := coredatabase.TransactionDB(ctx, r.db)
	result := db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "project_id"}, {Name: "external_reference"}},
		DoNothing: true,
	}).Create(&value)
	if result.Error != nil {
		return entity.Tenant{}, helpers.WriteError(result.Error)
	}
	if result.RowsAffected == 1 {
		return value, nil
	}
	// A separate statement observes a competing committed insertion under
	// PostgreSQL READ COMMITTED. An uncertain outcome can be replayed safely.
	var existing entity.Tenant
	err := db.Where(queries.FindByReference, value.ProjectID, value.ExternalReference).Take(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return entity.Tenant{}, constants.ErrConflict
	}
	if err != nil {
		return entity.Tenant{}, err
	}
	return existing, nil
}

func (r *TenantRepository) ChangeStatus(ctx context.Context, projectID, tenantID string, expectedVersion int64, next status.Status) (entity.Tenant, error) {
	var value entity.Tenant
	result := coredatabase.TransactionDB(ctx, r.db).Raw(queries.ChangeStatus, projectID, next, next, tenantID, expectedVersion, next, next).Scan(&value)
	if err := helpers.UpdateError(result); err != nil {
		return entity.Tenant{}, err
	}
	return value, nil
}

func (r *TenantRepository) InvalidateProjectSessions(ctx context.Context, projectID string) error {
	return coredatabase.TransactionDB(ctx, r.db).Exec(queries.InvalidateProjectSessions, projectID).Error
}
