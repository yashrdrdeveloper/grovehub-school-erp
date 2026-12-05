// Package foundation defines Identity's dependency on Foundation person operations.
package foundation

import person "grovehub/services/foundation/client/person"

type (
	Client                = person.Client
	Accessor              = person.Client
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
