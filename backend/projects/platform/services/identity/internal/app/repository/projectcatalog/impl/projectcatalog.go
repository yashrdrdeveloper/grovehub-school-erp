package impl

import (
	"context"

	"gorm.io/gorm"
	coredb "grovehub/libs/core/database"
	coreid "grovehub/libs/core/id"
	"grovehub/services/identity/client/projectcatalog"
	authority "grovehub/services/identity/internal/app/repository/authority/constants"
	repo "grovehub/services/identity/internal/app/repository/projectcatalog"
	"grovehub/services/identity/internal/app/repository/projectcatalog/constants"
	"grovehub/services/identity/internal/app/services/projectcatalog/operations/prepare"
)

type repository struct {
	db *gorm.DB
}

var _ repo.Repository = (*repository)(nil)

func New(db *gorm.DB) repo.Repository {
	return &repository{db: db}
}

type definition struct {
	ID        string
	Module    string
	Name      string
	FeatureID string
}

func (r *repository) Register(ctx context.Context, request projectcatalog.Request) (projectcatalog.Result, error) {
	projectID, err := prepare.Owner(ctx)
	if err != nil {
		return projectcatalog.Result{}, err
	}
	batch, err := prepare.Batch(projectID, request)
	if err != nil {
		return projectcatalog.Result{}, err
	}
	if r.db == nil {
		return projectcatalog.Result{}, coredb.ErrMissingDatabase
	}
	var result projectcatalog.Result
	err = coredb.RunTransaction(ctx, r.db, func(tx context.Context) error {
		db := coredb.TransactionDB(tx, r.db)
		if err := db.Exec(authority.LockGlobalShared).Error; err != nil {
			return err
		}
		for _, entry := range batch.Features {
			id, err := coreid.NewUUIDv7()
			if err != nil {
				return err
			}
			insert := db.Exec(constants.InsertFeature, id, entry.Code, entry.Module, entry.Name, projectID)
			if insert.Error != nil {
				return insert.Error
			}
			var stored definition
			found := db.Raw(constants.FindFeature, entry.Code, projectID).Scan(&stored)
			if found.Error != nil {
				return found.Error
			}
			if found.RowsAffected != 1 || stored.ID == "" || stored.Module != entry.Module || stored.Name != entry.Name {
				return projectcatalog.ErrConflict
			}
			result.FeaturesCreated += int(insert.RowsAffected)
		}
		for _, entry := range batch.Permissions {
			var feature definition
			found := db.Raw(constants.FindFeature, entry.FeatureCode, projectID).Scan(&feature)
			if found.Error != nil {
				return found.Error
			}
			if found.RowsAffected != 1 || feature.ID == "" || feature.Module != entry.Module {
				return projectcatalog.ErrConflict
			}
			id, err := coreid.NewUUIDv7()
			if err != nil {
				return err
			}
			insert := db.Exec(constants.InsertPermission, id, entry.Code, entry.Module, entry.Name, feature.ID, projectID)
			if insert.Error != nil {
				return insert.Error
			}
			var stored definition
			found = db.Raw(constants.FindPermission, entry.Code, projectID).Scan(&stored)
			if found.Error != nil {
				return found.Error
			}
			if found.RowsAffected != 1 || stored.ID == "" || stored.Module != entry.Module ||
				stored.Name != entry.Name || stored.FeatureID != feature.ID {
				return projectcatalog.ErrConflict
			}
			result.PermissionsCreated += int(insert.RowsAffected)
		}
		return nil
	})
	if err != nil {
		return projectcatalog.Result{}, err
	}
	return result, nil
}
