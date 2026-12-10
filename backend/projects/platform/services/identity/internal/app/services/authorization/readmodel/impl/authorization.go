package impl

import (
	"context"

	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/services/authorization/helpers"
	authorizationrepo "grovehub/services/identity/internal/app/services/authorization/readmodel"
	queries "grovehub/services/identity/internal/app/services/authorization/readmodel/constants/query"
	"grovehub/services/identity/internal/app/services/authorization/readmodel/helpers"
)

type Repository struct {
	db *gorm.DB
}

var _ authorizationrepo.Repository = (*Repository)(nil)

func New(db *gorm.DB) authorizationrepo.Repository {
	return &Repository{db: db}
}

func (repository *Repository) LoadSnapshot(ctx context.Context, tenantID string, accountID string) (authorizationrepo.Snapshot, error) {
	if utils.IsNull(ctx) || utils.IsEmpty(tenantID) || utils.IsEmpty(accountID) {
		return authorizationrepo.Snapshot{}, authorizationrepo.ErrScopeRequired
	}
	if utils.IsNull(repository) || utils.IsNull(repository.db) {
		return authorizationrepo.Snapshot{}, coredatabase.ErrMissingDatabase
	}
	projectID, err := ownership.Project(ctx, tenantID)
	if err != nil {
		return authorizationrepo.Snapshot{}, err
	}
	var rows []helpers.SnapshotRow
	result := coredatabase.TransactionDB(ctx, repository.db).Raw(queries.SnapshotQuery, projectID, tenantID, accountID).Scan(&rows)
	if result.Error != nil {
		return authorizationrepo.Snapshot{}, result.Error
	}
	snapshot, err := helpers.HydrateSnapshot(rows)
	if err != nil {
		return authorizationrepo.Snapshot{}, err
	}
	if utils.IsNotEqual(snapshot.AccountID, accountID) || utils.IsNotEqual(snapshot.TenantID, tenantID) {
		return authorizationrepo.Snapshot{}, authorizationrepo.ErrInvalidSnapshot
	}
	snapshot.ProjectID = projectID
	return snapshot, nil
}
