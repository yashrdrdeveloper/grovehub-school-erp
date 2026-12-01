package impl

import (
	"context"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/services/audit/internal/app/constants/pagination"
	"grovehub/services/audit/internal/app/entity"
	repositoryhelpers "grovehub/services/audit/internal/app/repository/helpers"
	queries "grovehub/services/audit/internal/app/repository/projectactivity/constants/query"
	"grovehub/services/audit/internal/app/repository/projectactivity/helpers"
)

func (repository *Repository) Search(ctx context.Context, projectID string, limit, offset int) ([]entity.ProjectActivity, error) {
	if utils.ValidateUUID(projectID) != nil || limit < 1 || limit > pagination.MaxLookaheadSize || offset < 0 || offset > pagination.MaxOffset {
		return nil, scope.ErrDenied
	}
	rows, err := repository.db.WithContext(ctx).Raw(queries.Search, projectID, limit, offset).Rows()
	if err != nil {
		return nil, err
	}
	return repositoryhelpers.CollectRows(rows, limit, helpers.Scan)
}
