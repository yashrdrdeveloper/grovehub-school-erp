package impl

import (
	"context"

	"gorm.io/gorm"

	coreannotation "grovehub/libs/core/annotation"
	coredb "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/client/projectcatalog"
	featurerepo "grovehub/services/identity/internal/app/repository/feature"
	permissionrepo "grovehub/services/identity/internal/app/repository/permission"
	queries "grovehub/services/identity/internal/app/services/authorization/authority/constants/query"
	repo "grovehub/services/identity/internal/app/services/projectcatalog"
	projectcatalogvalidator "grovehub/services/identity/internal/app/validators/projectcatalog"
)

type repository struct {
	db          *gorm.DB
	validator   projectcatalogvalidator.Validator
	features    featurerepo.ProjectRepository
	permissions permissionrepo.ProjectRepository
}

var _ repo.Repository = (*repository)(nil)

func New(db *gorm.DB, validator projectcatalogvalidator.Validator, features featurerepo.ProjectRepository, permissions permissionrepo.ProjectRepository) repo.Repository {
	return &repository{db: db, validator: validator, features: features, permissions: permissions}
}

func (r *repository) Register(ctx context.Context, request projectcatalog.Request) (projectcatalog.Result, error) {
	projectID, err := r.validator.Owner(ctx)
	if err != nil {
		return projectcatalog.Result{}, err
	}
	input, err := coreannotation.Process(projectcatalogvalidator.BatchInput{ProjectID: projectID, Request: request}, r.validator.BatchRules())
	if err != nil {
		return projectcatalog.Result{}, err
	}
	batch := input.Request
	if utils.IsNull(r) || utils.IsNull(r.db) {
		return projectcatalog.Result{}, coredb.ErrMissingDatabase
	}
	if utils.IsNull(r.features) || utils.IsNull(r.permissions) {
		return projectcatalog.Result{}, coredb.ErrMissingDatabase
	}
	var result projectcatalog.Result
	err = coredb.RunTransaction(ctx, r.db, func(tx context.Context) error {
		db := coredb.TransactionDB(tx, r.db)
		if err := db.Exec(queries.LockGlobalShared).Error; err != nil {
			return err
		}
		features, err := registerFeatures(tx, projectID, batch.Features, r.features)
		if err != nil {
			return err
		}
		permissions, err := registerPermissions(tx, projectID, batch.Permissions, r.features, r.permissions)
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
