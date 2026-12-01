package impl

import (
	"context"

	coredatabase "grovehub/libs/core/database"
	"grovehub/services/foundation/internal/app/entity"
	"grovehub/services/foundation/internal/app/repository/person/constants/query"
	personerrorshelpers "grovehub/services/foundation/internal/app/repository/person/helpers/errors"
)

func (repository *PersonRepository) FindByGID(ctx context.Context, gid string) (entity.Person, error) {
	var person entity.Person
	if err := coredatabase.TransactionDB(ctx, repository.db).Where(query.ByGID, gid).Take(&person).Error; err != nil {
		return entity.Person{}, personerrorshelpers.MapPersonReadError(err)
	}
	return person, nil
}

func (repository *PersonRepository) FindByIdempotencyKey(ctx context.Context, key string) (entity.Person, error) {
	var person entity.Person
	if err := coredatabase.TransactionDB(ctx, repository.db).Where(&entity.Person{IdempotencyKey: &key}).Take(&person).Error; err != nil {
		return entity.Person{}, personerrorshelpers.MapPersonReadError(err)
	}
	return person, nil
}
