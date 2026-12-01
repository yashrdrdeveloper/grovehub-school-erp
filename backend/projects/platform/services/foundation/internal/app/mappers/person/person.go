package person

import (
	persondto "grovehub/services/foundation/internal/app/dto/person"
	"grovehub/services/foundation/internal/app/entity"
)

// @Mapper PersonMapper
type PersonMapper interface {
	ToPersonGID(request persondto.PersonByGID) string
	ToPersonResponse(person entity.Person, contacts []entity.Contact) persondto.Person

	// @Mapping Value=contact.Value
	// @Mapping IsPrimary=contact.IsPrimary
	// @Mapping IsVerified=contact.IsVerified
	ToContactResponse(contact entity.Contact) persondto.ResponseContactValue

	// @Mapping GID=gid
	ToPersonErrorMetadata(gid string) persondto.PersonErrorMetadata
}
