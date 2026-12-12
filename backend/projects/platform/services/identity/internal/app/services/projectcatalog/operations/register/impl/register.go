package impl

import (
	"context"

	coreannotation "grovehub/libs/core/annotation"
	coredb "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/client/projectcatalog"
	featurerepo "grovehub/services/identity/internal/app/repository/feature"
	permissionrepo "grovehub/services/identity/internal/app/repository/permission"
	registeroperation "grovehub/services/identity/internal/app/services/projectcatalog/operations/register"
	"grovehub/services/identity/internal/app/transactions/advisorylock"
	projectcatalogvalidator "grovehub/services/identity/internal/app/validators/projectcatalog"
)

type Registration struct {
	uow         coredb.UnitOfWork
	locks       advisorylock.Locker
	validator   projectcatalogvalidator.Validator
	features    featurerepo.ProjectRepository
	permissions permissionrepo.ProjectRepository
}

var _ registeroperation.Registrar = (*Registration)(nil)

func New(uow coredb.UnitOfWork, locks advisorylock.Locker, validator projectcatalogvalidator.Validator, features featurerepo.ProjectRepository, permissions permissionrepo.ProjectRepository) registeroperation.Registrar {
	return &Registration{uow: uow, locks: locks, validator: validator, features: features, permissions: permissions}
}

func (r *Registration) Register(ctx context.Context, request projectcatalog.Request) (projectcatalog.Result, error) {
	if utils.IsNull(r) || utils.IsNull(r.validator) {
		return projectcatalog.Result{}, coredb.ErrMissingDatabase
	}
	projectID, err := r.validator.Owner(ctx)
	if err != nil {
		return projectcatalog.Result{}, err
	}
	input, err := coreannotation.Process(projectcatalogvalidator.BatchInput{ProjectID: projectID, Request: request}, r.validator.BatchRules())
	if err != nil {
		return projectcatalog.Result{}, err
	}
	batch := input.Request
	if utils.IsNull(r.uow) || utils.IsNull(r.locks) {
		return projectcatalog.Result{}, coredb.ErrMissingDatabase
	}
	if utils.IsNull(r.features) || utils.IsNull(r.permissions) {
		return projectcatalog.Result{}, coredb.ErrMissingDatabase
	}
	var result projectcatalog.Result
	err = r.uow.Run(ctx, func(tx context.Context) error {
		if err := r.locks.GlobalShared(tx); err != nil {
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
