package impl

import (
	"context"
	"errors"

	coreid "grovehub/libs/core/id"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/client/projectcatalog"
	"grovehub/services/identity/internal/app/entity"
	featurerepo "grovehub/services/identity/internal/app/repository/feature"
	permissionrepo "grovehub/services/identity/internal/app/repository/permission"
)

func registerPermissions(ctx context.Context, projectID string, entries []projectcatalog.Permission, features featurerepo.ProjectRepository, permissions permissionrepo.ProjectRepository) (int, error) {
	created := 0
	for _, entry := range entries {
		feature, err := features.GetByCodeForProject(ctx, entry.FeatureCode, projectID)
		if err != nil {
			if errors.Is(err, featurerepo.ErrNotFound) {
				return 0, projectcatalog.ErrConflict
			}
			return 0, err
		}
		if utils.IsEmpty(feature.FeatureID) || utils.IsNotEqual(feature.Module, entry.Module) {
			return 0, projectcatalog.ErrConflict
		}
		id, err := coreid.NewUUIDv7()
		if err != nil {
			return 0, err
		}
		featureID, project := feature.FeatureID, projectID
		inserted, err := permissions.CreateForProject(ctx, entity.Permission{PermissionID: id, Code: entry.Code, Module: entry.Module, Name: entry.Name, FeatureID: &featureID, ProjectID: &project})
		if err != nil {
			return 0, err
		}
		stored, err := permissions.GetByCodeForProject(ctx, entry.Code, projectID)
		if err != nil {
			if errors.Is(err, permissionrepo.ErrNotFound) {
				return 0, projectcatalog.ErrConflict
			}
			return 0, err
		}
		if utils.IsEmpty(stored.PermissionID) || utils.IsNotEqual(stored.Module, entry.Module) || utils.IsNotEqual(stored.Name, entry.Name) || utils.IsNull(stored.FeatureID) || utils.IsNotEqual(*stored.FeatureID, feature.FeatureID) || utils.IsNull(stored.ProjectID) || utils.IsNotEqual(*stored.ProjectID, projectID) {
			return 0, projectcatalog.ErrConflict
		}
		if inserted {
			created++
		}
	}
	return created, nil
}
