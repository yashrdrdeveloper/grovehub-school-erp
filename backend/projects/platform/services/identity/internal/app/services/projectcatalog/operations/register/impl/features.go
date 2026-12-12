package impl

import (
	"context"
	"errors"

	coreid "grovehub/libs/core/id"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/client/projectcatalog"
	"grovehub/services/identity/internal/app/entity"
	featurerepo "grovehub/services/identity/internal/app/repository/feature"
)

func registerFeatures(ctx context.Context, projectID string, entries []projectcatalog.Feature, features featurerepo.ProjectRepository) (int, error) {
	created := 0
	for _, entry := range entries {
		id, err := coreid.NewUUIDv7()
		if err != nil {
			return 0, err
		}
		project := projectID
		inserted, err := features.CreateForProject(ctx, entity.Feature{FeatureID: id, Code: entry.Code, Module: entry.Module, Name: entry.Name, ProjectID: &project})
		if err != nil {
			return 0, err
		}
		stored, err := features.GetByCodeForProject(ctx, entry.Code, projectID)
		if err != nil {
			if errors.Is(err, featurerepo.ErrNotFound) {
				return 0, projectcatalog.ErrConflict
			}
			return 0, err
		}
		if utils.IsEmpty(stored.FeatureID) || utils.IsNotEqual(stored.Module, entry.Module) || utils.IsNotEqual(stored.Name, entry.Name) || utils.IsNull(stored.ProjectID) || utils.IsNotEqual(*stored.ProjectID, projectID) {
			return 0, projectcatalog.ErrConflict
		}
		if inserted {
			created++
		}
	}
	return created, nil
}
