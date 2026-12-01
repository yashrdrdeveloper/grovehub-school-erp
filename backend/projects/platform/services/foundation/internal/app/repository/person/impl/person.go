package impl

import (
	"context"

	"gorm.io/gorm"

	coresearch "grovehub/libs/core/search"
	"grovehub/services/foundation/internal/app/entity"
	personrepository "grovehub/services/foundation/internal/app/repository/person"
)

type PersonRepository struct {
	db *gorm.DB
}

func NewPersonRepository(db *gorm.DB) personrepository.PersonRepository {
	return &PersonRepository{db: db}
}

var _ personrepository.PersonRepository = (*PersonRepository)(nil)

// @Searchable impl=PersonRepository entity=Person config=search.PersonConfig alias=p
// @Filterable fields=gid,firstName,middleName,lastName,status,createdAt,updatedAt,contacts.email,contacts.phone,contacts.primaryEmail,contacts.primaryPhone,contacts.verifiedEmail,contacts.verifiedPhone
// @Sortable fields=gid,firstName,lastName,createdAt,updatedAt
// @Cursor field=gid
// Search delegates the approved, cursor-safe search query to generated plumbing.
func (repository *PersonRepository) Search(ctx context.Context, query coresearch.Query[string]) (coresearch.QueryResult[entity.Person], error) {
	return repository.searchGenerated(ctx, query)
}
