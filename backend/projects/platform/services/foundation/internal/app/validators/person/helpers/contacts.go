package helpers

import (
	coreerrors "grovehub/libs/core/errors"
	coreutils "grovehub/libs/core/utils"
	domainconstants "grovehub/services/foundation/internal/app/constants/domain"
	personerror "grovehub/services/foundation/internal/app/constants/error"
	persondto "grovehub/services/foundation/internal/app/dto/person"
	"grovehub/services/foundation/internal/app/entity"
	validationconstants "grovehub/services/foundation/internal/app/validators/person/constants"
)

// NormalizeContacts canonicalizes contact values only. Cross-field rules
// such as duplicate and primary-contact limits run after DTO tag validation.
func NormalizeContacts(request persondto.Contacts) (persondto.Contacts, error) {
	emails, err := normalizeContactGroup(request.Emails, normalizeEmail)
	if err != nil {
		return persondto.Contacts{}, err
	}
	phones, err := normalizeContactGroup(request.Phones, normalizePhone)
	if err != nil {
		return persondto.Contacts{}, err
	}
	return persondto.Contacts{Emails: emails, Phones: phones}, nil
}

// ValidateContacts enforces request-level contact rules on normalized values.
func ValidateContacts(request persondto.Contacts) error {
	if len(request.Emails) > validationconstants.MaxContactsPerType || len(request.Phones) > validationconstants.MaxContactsPerType {
		return coreerrors.NewError(personerror.InvalidPersonContact)
	}
	seen := make(map[entity.ContactIdentity]struct{}, len(request.Emails)+len(request.Phones))
	for _, group := range []struct {
		kind   domainconstants.ContactType
		values []persondto.ContactValue
	}{
		{domainconstants.ContactTypeEmail, request.Emails},
		{domainconstants.ContactTypePhone, request.Phones},
	} {
		primaryCount := 0
		for _, contact := range group.values {
			key := entity.ContactIdentity{Type: group.kind, NormalizedValue: contact.Value}
			if _, duplicate := seen[key]; duplicate {
				return coreerrors.NewError(personerror.InvalidPersonContact)
			}
			seen[key] = struct{}{}
			if contact.IsPrimary {
				primaryCount++
				if primaryCount > validationconstants.MaxPrimaryPerType {
					return coreerrors.NewError(personerror.InvalidPersonContact)
				}
			}
		}
	}
	return nil
}

func normalizeContactGroup(
	values []persondto.ContactValue,
	normalize func(string) (string, error),
) ([]persondto.ContactValue, error) {
	normalized := make([]persondto.ContactValue, 0, len(values))
	for _, contact := range values {
		value, err := normalize(contact.Value)
		if err != nil {
			return nil, err
		}
		normalized = append(normalized, persondto.ContactValue{
			Value:     value,
			IsPrimary: contact.IsPrimary,
		})
	}
	return normalized, nil
}

func normalizeEmail(value string) (string, error) {
	normalized, err := coreutils.NormalizeEmail(value)
	if err != nil {
		return "", coreerrors.NewError(personerror.InvalidPersonContact)
	}
	return normalized, nil
}

func normalizePhone(value string) (string, error) {
	normalized, err := coreutils.NormalizePhone(value)
	if err != nil {
		return "", coreerrors.NewError(personerror.InvalidPersonContact)
	}
	return normalized, nil
}
