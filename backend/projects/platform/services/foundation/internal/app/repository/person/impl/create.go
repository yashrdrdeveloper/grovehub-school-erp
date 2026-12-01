package impl

import (
	"context"

	coredatabase "grovehub/libs/core/database"
	"grovehub/services/foundation/internal/app/entity"
	personerrorshelpers "grovehub/services/foundation/internal/app/repository/person/helpers/errors"
)

func (repository *PersonRepository) Create(ctx context.Context, person entity.Person) error {
	return personerrorshelpers.MapPersonWriteError(coredatabase.TransactionDB(ctx, repository.db).Create(&person).Error)
}
