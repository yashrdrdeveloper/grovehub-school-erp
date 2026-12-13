package person

import (
	"grovehub/services/foundation/client/person/constants"
	"grovehub/services/foundation/client/person/dto"
	"grovehub/services/foundation/client/person/events"
	internal "grovehub/services/foundation/internal/app/client/person"
	implementation "grovehub/services/foundation/internal/app/client/person/impl"
)

type Client = internal.Client

var New = implementation.NewPersonClient

type (
	CreatePersonRequest     = dto.CreatePersonRequest
	ResolvePersonRequest    = dto.ResolvePersonRequest
	ResolvePerson           = dto.ResolvePerson
	GetPersonByGIDRequest   = dto.GetPersonByGIDRequest
	UpdatePersonRequest     = dto.UpdatePersonRequest
	SearchPersonsRequest    = dto.SearchPersonsRequest
	DeactivatePersonRequest = dto.DeactivatePersonRequest
	CreatePerson            = dto.CreatePerson
	UpdatePerson            = dto.UpdatePerson
	PersonNames             = dto.PersonNames
	PersonByGID             = dto.PersonByGID
	ContactValue            = dto.ContactValue
	Contacts                = dto.Contacts
	ResponseContactValue    = dto.ResponseContactValue
	ResponseContacts        = dto.ResponseContacts
	Person                  = dto.Person
	PersonErrorMetadata     = dto.PersonErrorMetadata
	ChangedEvent            = events.ChangedEvent
)

var (
	InvalidPersonGID      = constants.InvalidPersonGID
	InvalidPersonRequest  = constants.InvalidPersonRequest
	InvalidPersonContact  = constants.InvalidPersonContact
	PersonNotFound        = constants.PersonNotFound
	PersonContactConflict = constants.PersonContactConflict
)

const (
	ChangedEventType = events.ChangedEventType
	ChangedTopic     = events.ChangedTopic
)
