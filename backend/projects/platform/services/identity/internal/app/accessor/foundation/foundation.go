// Package foundation defines Identity's dependency on Foundation person operations.
package foundation

import (
	"context"

	person "grovehub/services/foundation/client/person"
)

type (
	GetPersonByGIDRequest = person.GetPersonByGIDRequest
	PersonByGID           = person.PersonByGID
	Person                = person.Person
	SearchPersonsRequest  = person.SearchPersonsRequest
	CreatePersonRequest   = person.CreatePersonRequest
	ResolvePersonRequest  = person.ResolvePersonRequest
	ResolvePerson         = person.ResolvePerson
	CreatePerson          = person.CreatePerson
	PersonNames           = person.PersonNames
	Contacts              = person.Contacts
	ContactValue          = person.ContactValue
)

// @Accessor foundationAccessor
type Accessor interface {
	// @RequestConsumer person.GetPersonByGID
	GetPersonByGID(ctx context.Context, request person.GetPersonByGIDRequest) (person.Person, error)
	// @RequestConsumer person.ResolvePerson
	ResolvePerson(ctx context.Context, request person.ResolvePersonRequest) (person.Person, error)
}
