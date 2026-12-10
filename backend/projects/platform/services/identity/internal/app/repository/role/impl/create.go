package impl

import (
	"context"
	"strings"

	coredatabase "grovehub/libs/core/database"
	coreid "grovehub/libs/core/id"
	"grovehub/services/identity/internal/app/repository/role"
	queries "grovehub/services/identity/internal/app/repository/role/constants/query"
	"grovehub/services/identity/internal/app/repository/role/helpers"
)

func (repository *Repository) CreateDraft(ctx context.Context, draft role.Draft) (role.Detail, error) {
	if !repository.available(ctx) {
		return role.Detail{}, coredatabase.ErrMissingDatabase
	}
	identifier, err := coreid.NewUUIDv7()
	if err != nil {
		return role.Detail{}, err
	}
	var detail role.Detail
	err = coredatabase.RunTransaction(ctx, repository.db, func(tx context.Context) error {
		db := coredatabase.TransactionDB(tx, repository.db)
		normalizedName := strings.ToLower(draft.Name)
		searchDetails := strings.ToLower(strings.TrimSpace(draft.Name + " " + draft.Description))
		if err := db.Exec(queries.InsertDraft, identifier, draft.TenantID, draft.Name, normalizedName, draft.Description, searchDetails, draft.ActorID, draft.ActorID).Error; err != nil {
			return helpers.MapWriteError(err)
		}
		var err error
		detail, err = repository.FindByID(tx, draft.TenantID, identifier)
		return err
	})
	if err != nil {
		return role.Detail{}, err
	}
	return detail, nil
}
