package impl

import (
	"context"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/services/authorization/helpers"
	authorizationrepo "grovehub/services/identity/internal/app/services/authorization/readmodel"
	"grovehub/services/identity/internal/app/services/authorization/readmodel/helpers"
	authorizationtx "grovehub/services/identity/internal/app/transactions/authorization"
)

type Repository struct {
	rows authorizationtx.SnapshotReader
}

var _ authorizationrepo.Repository = (*Repository)(nil)

func New(rows authorizationtx.SnapshotReader) authorizationrepo.Repository {
	return &Repository{rows: rows}
}

func (repository *Repository) LoadSnapshot(ctx context.Context, tenantID, accountID string) (authorizationrepo.Snapshot, error) {
	if utils.IsNull(ctx) || utils.IsEmpty(tenantID) || utils.IsEmpty(accountID) {
		return authorizationrepo.Snapshot{}, authorizationrepo.ErrScopeRequired
	}
	if utils.IsNull(repository) || utils.IsNull(repository.rows) {
		return authorizationrepo.Snapshot{}, coredatabase.ErrMissingDatabase
	}
	projectID, err := ownership.Project(ctx, tenantID)
	if err != nil {
		return authorizationrepo.Snapshot{}, err
	}
	rows, err := repository.rows.LoadSnapshotRows(ctx, projectID, tenantID, accountID)
	if err != nil {
		return authorizationrepo.Snapshot{}, err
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
