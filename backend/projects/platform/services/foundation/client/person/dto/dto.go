package dto

import internal "grovehub/services/foundation/internal/app/dto/person"

type (
	CreatePersonRequest     = internal.CreatePersonRequest
	ResolvePersonRequest    = internal.ResolvePersonRequest
	ResolvePerson           = internal.ResolvePerson
	GetPersonByGIDRequest   = internal.GetPersonByGIDRequest
	UpdatePersonRequest     = internal.UpdatePersonRequest
	SearchPersonsRequest    = internal.SearchPersonsRequest
	DeactivatePersonRequest = internal.DeactivatePersonRequest
	CreatePerson            = internal.CreatePerson
	UpdatePerson            = internal.UpdatePerson
	PersonNames             = internal.PersonNames
	PersonByGID             = internal.PersonByGID
	ContactValue            = internal.ContactValue
	Contacts                = internal.Contacts
	ResponseContactValue    = internal.ResponseContactValue
	ResponseContacts        = internal.ResponseContacts
	Person                  = internal.Person
	PersonErrorMetadata     = internal.PersonErrorMetadata
)
