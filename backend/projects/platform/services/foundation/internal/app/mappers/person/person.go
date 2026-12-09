package person

import (
	persondto "grovehub/services/foundation/internal/app/dto/person"
	"grovehub/services/foundation/internal/app/entity"
	mapperinput "grovehub/services/foundation/internal/app/mappers/person/input"
)

// @Mapper PersonMapper
type PersonMapper interface {
	ToPersonResponse(person entity.Person, contacts []entity.Contact) persondto.Person

	// @Mapping GID=value.Person.GID
	// @Mapping FirstName=value.Person.FirstName
	// @Mapping MiddleName=mapper.nullableString(value.Person.MiddleName)
	// @Mapping LastName=value.Person.LastName
	// @Mapping Contacts=mapper.groupContacts(value.Contacts, mapper.ToContactResponse)
	// @Mapping Status=string(value.Person.Status)
	// @Mapping Version=value.Person.Version
	// @Mapping CreatedAt=value.Person.CreatedAt
	// @Mapping UpdatedAt=value.Person.UpdatedAt
	MapPersonResponse(value mapperinput.PersonResponse) persondto.Person

	// @Mapping Value=contact.Value
	// @Mapping IsPrimary=contact.IsPrimary
	// @Mapping IsVerified=contact.IsVerified
	ToContactResponse(contact entity.Contact) persondto.ResponseContactValue

	// @Mapping GID=gid
	ToPersonErrorMetadata(gid string) persondto.PersonErrorMetadata
}
