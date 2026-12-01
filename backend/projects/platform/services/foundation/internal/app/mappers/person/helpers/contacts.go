package helpers

import (
	persondto "grovehub/services/foundation/internal/app/dto/person"
	"grovehub/services/foundation/internal/app/entity"
)

// GroupContacts preserves the response's non-nil lists and ignores unsupported contact types.
func GroupContacts(
	contacts []entity.Contact,
	mapContact func(entity.Contact) persondto.ResponseContactValue,
) persondto.ResponseContacts {
	result := persondto.ResponseContacts{
		Emails: make([]persondto.ResponseContactValue, 0),
		Phones: make([]persondto.ResponseContactValue, 0),
	}

	for _, contact := range contacts {
		switch contact.Type {
		case entity.ContactTypeEmail:
			result.Emails = append(result.Emails, mapContact(contact))
		case entity.ContactTypePhone:
			result.Phones = append(result.Phones, mapContact(contact))
		}
	}

	return result
}
