// Package helpers contains Person functions shared across operations.
package helpers

import (
	"grovehub/libs/core/utils"
	domainconstants "grovehub/services/foundation/internal/app/constants/domain"
	persondto "grovehub/services/foundation/internal/app/dto/person"
	"grovehub/services/foundation/internal/app/entity"
)

func BuildContacts(request persondto.Contacts, existing []entity.Contact) []entity.Contact {
	existingVerification := make(map[entity.ContactIdentity]bool, len(existing))
	for _, contact := range existing {
		existingVerification[contact.Identity()] = contact.IsVerified
	}

	contacts := make([]entity.Contact, 0, len(request.Emails)+len(request.Phones))
	contacts = append(contacts, buildContactGroup(
		domainconstants.ContactTypeEmail,
		request.Emails,
		existingVerification,
	)...)
	contacts = append(contacts, buildContactGroup(
		domainconstants.ContactTypePhone,
		request.Phones,
		existingVerification,
	)...)
	return contacts
}

func buildContactGroup(
	contactType domainconstants.ContactType,
	values []persondto.ContactValue,
	existingVerification map[entity.ContactIdentity]bool,
) []entity.Contact {
	contacts := make([]entity.Contact, 0, len(values))
	for _, contact := range values {
		key := entity.ContactIdentity{Type: contactType, NormalizedValue: contact.Value}
		contacts = append(contacts, entity.Contact{
			Type:            contactType,
			Value:           contact.Value,
			NormalizedValue: contact.Value,
			IsPrimary:       contact.IsPrimary,
			IsVerified:      existingVerification[key],
		})
	}
	return contacts
}

// AssociateContacts applies Person ownership and audit timestamps to separate Contact entities.
func AssociateContacts(person entity.Person, contacts []entity.Contact) []entity.Contact {
	associated := CopyContacts(contacts)
	for index := range associated {
		associated[index].PersonGID = person.GID
		if associated[index].CreatedAt.IsZero() {
			associated[index].CreatedAt = person.UpdatedAt
		}
		associated[index].UpdatedAt = person.UpdatedAt
	}
	return associated
}

// CopyContacts preserves the previous service API's defensive-copy semantics.
func CopyContacts(contacts []entity.Contact) []entity.Contact {
	if utils.IsEmpty(contacts) {
		return nil
	}
	return append([]entity.Contact(nil), contacts...)
}
