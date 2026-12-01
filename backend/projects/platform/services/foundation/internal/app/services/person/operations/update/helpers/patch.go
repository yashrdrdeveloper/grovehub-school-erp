// Package helpers owns PATCH application and contact ownership for Person Update.
package helpers

import (
	"context"

	coreutils "grovehub/libs/core/utils"
	persondto "grovehub/services/foundation/internal/app/dto/person"
	"grovehub/services/foundation/internal/app/entity"
	foundationmappers "grovehub/services/foundation/internal/app/mappers/person"
	contactrepository "grovehub/services/foundation/internal/app/repository/contact"
	servicehelpers "grovehub/services/foundation/internal/app/services/person/helpers"
)

func ApplyPersonUpdate(ctx context.Context, person entity.Person, contacts []entity.Contact, request persondto.UpdatePerson, contactRepository contactrepository.ContactRepository, mapper foundationmappers.PersonMapper) (entity.Person, []entity.Contact, bool, error) {
	updatedPerson, changed := applyNames(person, request)
	updatedContacts := servicehelpers.CopyContacts(contacts)
	if !request.Contacts.Set {
		return updatedPerson, updatedContacts, changed, nil
	}
	var newContacts []entity.Contact
	if coreutils.IsNotNull(request.Contacts.Value) {
		newContacts = servicehelpers.BuildContacts(*request.Contacts.Value, contacts)
		if err := ensureContactsBelongToPerson(ctx, person.GID, newContacts, contactRepository, mapper); err != nil {
			return entity.Person{}, nil, false, err
		}
	}
	if !ContactsEqual(newContacts, contacts) {
		updatedContacts = servicehelpers.CopyContacts(newContacts)
		changed = true
	}
	return updatedPerson, updatedContacts, changed, nil
}
