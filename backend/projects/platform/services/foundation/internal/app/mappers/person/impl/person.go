package impl

import (
	coreutils "grovehub/libs/core/utils"
	persondto "grovehub/services/foundation/internal/app/dto/person"
	"grovehub/services/foundation/internal/app/entity"
	foundationmappers "grovehub/services/foundation/internal/app/mappers/person"
	"grovehub/services/foundation/internal/app/mappers/person/helpers"
	mapperinput "grovehub/services/foundation/internal/app/mappers/person/input"
)

type PersonMapper struct{}

var _ foundationmappers.PersonMapper = (*PersonMapper)(nil)

func NewPersonMapper() foundationmappers.PersonMapper {
	return &PersonMapper{}
}

func (mapper *PersonMapper) ToPersonResponse(person entity.Person, personContacts []entity.Contact) persondto.Person {
	return mapper.MapPersonResponse(mapperinput.PersonResponse{Person: person, Contacts: personContacts})
}

func (*PersonMapper) nullableString(value *string) string {
	return coreutils.NullableString(value)
}

func (mapper *PersonMapper) groupContacts(contacts []entity.Contact, mapContact func(entity.Contact) persondto.ResponseContactValue) persondto.ResponseContacts {
	return helpers.GroupContacts(contacts, mapContact)
}
