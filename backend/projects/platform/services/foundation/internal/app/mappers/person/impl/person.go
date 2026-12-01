package impl

import (
	coreutils "grovehub/libs/core/utils"
	persondto "grovehub/services/foundation/internal/app/dto/person"
	"grovehub/services/foundation/internal/app/entity"
	foundationmappers "grovehub/services/foundation/internal/app/mappers/person"
	"grovehub/services/foundation/internal/app/mappers/person/helpers"
)

type PersonMapper struct{}

var _ foundationmappers.PersonMapper = (*PersonMapper)(nil)

func NewPersonMapper() foundationmappers.PersonMapper {
	return &PersonMapper{}
}

func (mapper *PersonMapper) ToPersonGID(request persondto.PersonByGID) string {
	return request.GID
}

func (mapper *PersonMapper) ToPersonResponse(person entity.Person, personContacts []entity.Contact) persondto.Person {
	return persondto.Person{
		GID:        person.GID,
		FirstName:  person.FirstName,
		MiddleName: coreutils.NullableString(person.MiddleName),
		LastName:   person.LastName,
		Contacts:   helpers.GroupContacts(personContacts, mapper.ToContactResponse),
		Status:     string(person.Status),
		Version:    person.Version,
		CreatedAt:  person.CreatedAt,
		UpdatedAt:  person.UpdatedAt,
	}
}
