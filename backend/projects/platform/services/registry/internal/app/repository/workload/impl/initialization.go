package impl

import (
	"context"
	"errors"
	coredatabase "grovehub/libs/core/database"
	errorconstants "grovehub/services/registry/internal/app/constants/error"
	"grovehub/services/registry/internal/app/entity"
	"grovehub/services/registry/internal/app/repository/workload"
	"grovehub/services/registry/internal/app/repository/workload/constants/query"

	"gorm.io/gorm"
)

func (r *WorkloadRepository) LockForInitialization(ctx context.Context) (bool, error) {
	if !coredatabase.TransactionActive(ctx) {
		return false, errors.New(errorconstants.RegistryDatabaseAndLiveContextRequiredMessage)
	}
	db := coredatabase.TransactionDB(ctx, r.db).WithContext(ctx)
	var owner bool
	if err := db.Raw(query.DatabaseOwner).Scan(&owner).Error; err != nil {
		return false, err
	}
	if !owner {
		return false, errors.New(errorconstants.RegistryDatabaseOwnerRequiredMessage)
	}
	if err := db.Exec(query.LockTable).Error; err != nil {
		return false, err
	}
	var count int64
	if err := db.Model(&entity.Workload{}).Count(&count).Error; err != nil {
		return false, err
	}
	return count == 0, nil
}

func NewInitializationRepository(db *gorm.DB) workload.InitializationRepository {
	return &WorkloadRepository{db: db}
}
