package impl

import (
	"context"

	"gorm.io/gorm"

	coreannotation "grovehub/libs/core/annotation"
	coredb "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/client/projectcatalog"
	authority "grovehub/services/identity/internal/app/repository/authority/constants"
	repo "grovehub/services/identity/internal/app/repository/projectcatalog"
	projectcatalogvalidator "grovehub/services/identity/internal/app/validators/projectcatalog"
	validation "grovehub/services/identity/internal/app/validators/projectcatalog/impl"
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
	projectID, err := validation.NewProjectCatalogValidator().Owner(ctx)
	if err != nil {
		return projectcatalog.Result{}, err
	}
	input, err := coreannotation.Process(projectcatalogvalidator.BatchInput{ProjectID: projectID, Request: request}, validation.NewProjectCatalogValidator().BatchRules())
	if err != nil {
		return projectcatalog.Result{}, err
	}
	batch := input.Request
	if utils.IsNull(r) || utils.IsNull(r.db) {
		return projectcatalog.Result{}, coredb.ErrMissingDatabase
	}
	var result projectcatalog.Result
	err = coredb.RunTransaction(ctx, r.db, func(tx context.Context) error {
		db := coredb.TransactionDB(tx, r.db)
		if err := db.Exec(authority.LockGlobalShared).Error; err != nil {
			return err
		}
		features, err := registerFeatures(db, projectID, batch.Features)
		if err != nil {
			return err
		}
		permissions, err := registerPermissions(db, projectID, batch.Permissions)
		if err != nil {
			return err
		}
		result.FeaturesCreated = features
		result.PermissionsCreated = permissions
		return nil
	})
	if err != nil {
		return projectcatalog.Result{}, err
	}
	return result, nil
}
