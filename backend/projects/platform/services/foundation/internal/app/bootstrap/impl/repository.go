package impl

import (
	"context"

	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/services/foundation/internal/app/bootstrap/constants"
	"grovehub/services/foundation/internal/app/bootstrap/contracts"
	"grovehub/services/foundation/internal/app/bootstrap/helpers"
	"grovehub/services/foundation/internal/app/repository/contact"
	contactimpl "grovehub/services/foundation/internal/app/repository/contact/impl"
	"grovehub/services/foundation/internal/app/repository/person"
	personimpl "grovehub/services/foundation/internal/app/repository/person/impl"
)

type repositories struct {
	persons    person.PersonRepository
	contacts   contact.ContactRepository
	unitOfWork coredatabase.UnitOfWork
	schema     contracts.SchemaChecks
}

func newRepositories(db *gorm.DB) repositories {
	return repositories{
		persons:    personimpl.NewPersonRepository(db),
		contacts:   contactimpl.NewContactRepository(db),
		unitOfWork: coredatabase.NewUnitOfWork(db),
		schema: contracts.SchemaChecks{
			constants.PersonSchema: {
				Run: func(ctx context.Context) error { return personimpl.CheckSchema(ctx, db) },
				Err: constants.ErrPersonSchemaRequired,
			},
			constants.ContactSchema: {
				Run: func(ctx context.Context) error { return contactimpl.CheckSchema(ctx, db) },
				Err: constants.ErrContactSchemaRequired,
			},
		},
	}
}

func (r repositories) checkSchema(ctx context.Context) error {
	return helpers.CheckSchema(ctx, r.schema)
}
