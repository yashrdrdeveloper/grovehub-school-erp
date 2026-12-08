package helpers

import (
	domainconstants "grovehub/services/foundation/internal/app/constants/domain"
	"strings"

	coresearch "grovehub/libs/core/search"
	coreutils "grovehub/libs/core/utils"
	searchfield "grovehub/services/foundation/internal/app/constants/search"
)

// Person owns the allowed fields and their normalizers, not generic
// operator mechanics or filter iteration.
var personSearchFields = map[string]coresearch.FieldSpec{
	searchfield.GID:           equalitySearchField(normalizeGIDSearchValue),
	searchfield.FirstName:     nameSearchField(),
	searchfield.MiddleName:    nameSearchField(),
	searchfield.LastName:      nameSearchField(),
	searchfield.Status:        equalitySearchField(normalizeStatusSearchValue),
	searchfield.CreatedAt:     timeSearchField(),
	searchfield.UpdatedAt:     timeSearchField(),
	searchfield.Email:         contactSearchField(normalizeEmailSearchValue),
	searchfield.PrimaryEmail:  contactSearchField(normalizeEmailSearchValue),
	searchfield.VerifiedEmail: contactSearchField(normalizeEmailSearchValue),
	searchfield.Phone:         contactSearchField(normalizePhoneSearchFieldValue),
	searchfield.PrimaryPhone:  contactSearchField(normalizePhoneSearchFieldValue),
	searchfield.VerifiedPhone: contactSearchField(normalizePhoneSearchFieldValue),
}

func nameSearchField() coresearch.FieldSpec {
	return coresearch.FieldSpec{
		Operators: coresearch.TextOperators(),
		Normalizer: func(_ coresearch.Operator, value string) (string, error) {
			normalized := strings.ToLower(strings.TrimSpace(value))
			if coreutils.IsEmpty(normalized) {
				return "", invalidPersonSearch()
			}
			return normalized, nil
		},
	}
}

func timeSearchField() coresearch.FieldSpec {
	return coresearch.FieldSpec{Operators: coresearch.TimeOperators(), Normalizer: normalizeTimeSearchValue}
}

func contactSearchField(normalizer coresearch.ValueNormalizer) coresearch.FieldSpec {
	return coresearch.FieldSpec{Operators: coresearch.TextOperators(), Normalizer: normalizer}
}

func equalitySearchField(normalizer coresearch.ValueNormalizer) coresearch.FieldSpec {
	return coresearch.FieldSpec{Operators: coresearch.EqualityOperators(), Normalizer: normalizer}
}

func normalizeGIDSearchValue(_ coresearch.Operator, value string) (string, error) {
	normalized, err := coreutils.NormalizeUUIDv7(value)
	if err != nil {
		return "", invalidPersonSearch()
	}
	return normalized, nil
}

func normalizeStatusSearchValue(_ coresearch.Operator, value string) (string, error) {
	status := strings.ToUpper(strings.TrimSpace(value))
	allowed := map[string]struct{}{
		string(domainconstants.PersonStatusActive):      {},
		string(domainconstants.PersonStatusDeactivated): {},
	}
	if _, ok := allowed[status]; !ok {
		return "", invalidPersonSearch()
	}
	return status, nil
}

func normalizeTimeSearchValue(_ coresearch.Operator, value string) (string, error) {
	normalized, err := coreutils.NormalizeRFC3339UTC(value)
	if err != nil {
		return "", invalidPersonSearch()
	}
	return normalized, nil
}

func normalizeEmailSearchValue(operator coresearch.Operator, value string) (string, error) {
	value = strings.TrimSpace(value)
	if coresearch.IsPartialOperator(operator) {
		if coreutils.IsEmpty(value) {
			return "", invalidPersonSearch()
		}
		return strings.ToLower(value), nil
	}
	return normalizeEmail(value)
}

func normalizePhoneSearchFieldValue(operator coresearch.Operator, value string) (string, error) {
	if coresearch.IsPartialOperator(operator) {
		normalized, err := coreutils.NormalizePhoneCharacters(value)
		if err != nil || coreutils.IsEmpty(normalized) {
			return "", invalidPersonSearch()
		}
		return normalized, nil
	}
	return normalizePhone(value)
}
