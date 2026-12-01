package impl

import (
	"context"

	coredatabase "grovehub/libs/core/database"
	"grovehub/services/foundation/internal/app/entity"
	repositoryerrors "grovehub/services/foundation/internal/app/repository/constants/errors"
	"grovehub/services/foundation/internal/app/repository/person/constants/query"
	personerrorshelpers "grovehub/services/foundation/internal/app/repository/person/helpers/errors"
)

func (repository *PersonRepository) Update(ctx context.Context, person entity.Person) error {
	expectedVersion := person.Version - 1
	result := coredatabase.TransactionDB(ctx, repository.db).
		Model(&entity.Person{}).
		Where(query.ByGIDAndVersion, person.GID, expectedVersion).
		Updates(map[string]any{
			query.ColumnFirstName:      person.FirstName,
			query.ColumnMiddleName:     person.MiddleName,
			query.ColumnLastName:       person.LastName,
			query.ColumnStatus:         person.Status,
			query.ColumnVersion:        person.Version,
			query.ColumnSearchDetails:  person.SearchDetails,
			query.ColumnUpdatedAt:      person.UpdatedAt,
		})
	if result.Error != nil {
		return personerrorshelpers.MapPersonWriteError(result.Error)
	}
	if result.RowsAffected == 0 {
		return repositoryerrors.ErrPersonVersionConflict
	}
	return nil
}
