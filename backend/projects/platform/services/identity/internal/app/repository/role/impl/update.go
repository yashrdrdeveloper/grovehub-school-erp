package impl

import (
	"context"
	"strings"

	"github.com/google/uuid"

	coredatabase "grovehub/libs/core/database"
	"grovehub/services/identity/internal/app/repository/role"
	queries "grovehub/services/identity/internal/app/repository/role/constants/query"
	"grovehub/services/identity/internal/app/repository/role/helpers"
)

func (repository *Repository) UpdateMetadata(ctx context.Context, update role.MetadataUpdate) (role.Detail, error) {
	identifier, err := uuid.Parse(update.RoleID)
	if err != nil || identifier == uuid.Nil {
		return role.Detail{}, role.ErrNotFound
	}
	if update.Version < 1 {
		return role.Detail{}, role.ErrVersionConflict
	}
	if !repository.available(ctx) {
		return role.Detail{}, coredatabase.ErrMissingDatabase
	}
	var detail role.Detail
	err = coredatabase.RunTransaction(ctx, repository.db, func(tx context.Context) error {
		db := coredatabase.TransactionDB(tx, repository.db)
		normalizedName := strings.ToLower(update.Name)
		searchDetails := strings.ToLower(strings.TrimSpace(update.Name + " " + update.Description))
		result := db.Exec(queries.UpdateMetadata, update.Name, normalizedName, update.Description, searchDetails, update.ActorID, update.TenantID, identifier.String(), update.Version)
		if result.Error != nil {
			return helpers.MapWriteError(result.Error)
		}
		if result.RowsAffected != 1 {
			if _, err := repository.FindByID(tx, update.TenantID, identifier.String()); err != nil {
				return err
			}
			return role.ErrVersionConflict
		}
		var err error
		detail, err = repository.FindByID(tx, update.TenantID, identifier.String())
		return err
	})
	if err != nil {
		return role.Detail{}, err
	}
	return detail, nil
}
