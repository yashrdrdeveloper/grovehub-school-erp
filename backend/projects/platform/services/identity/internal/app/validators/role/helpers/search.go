package helpers

import (
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	"strings"

	"github.com/google/uuid"
	"unicode/utf8"

	coresearch "grovehub/libs/core/search"
	coreutils "grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	apperrors "grovehub/services/identity/internal/app/constants/error"
	searchfield "grovehub/services/identity/internal/app/constants/search"
	authhelpers "grovehub/services/identity/internal/app/helpers/authorization"
)

var ErrInvalidSearch = apperrors.ErrInvalidRoleSearch

func normalizeID(_ coresearch.Operator, value string) (string, error) {
	id, err := uuid.Parse(value)
	if err != nil || coreutils.IsEqual(id, uuid.Nil) {
		return "", ErrInvalidSearch
	}
	return id.String(), nil
}

func normalizeName(_ coresearch.Operator, value string) (string, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	if coreutils.IsEmpty(value) || !utf8.ValidString(value) || strings.ContainsRune(value, 0) {
		return "", ErrInvalidSearch
	}
	return value, nil
}

func normalizeStatus(_ coresearch.Operator, value string) (string, error) {
	status := domainconstants.RoleStatus(strings.ToUpper(strings.TrimSpace(value)))
	if coreutils.IsNotEqual(status, domainconstants.RoleActive) && coreutils.IsNotEqual(status, domainconstants.RoleInactive) {
		return "", ErrInvalidSearch
	}
	return string(status), nil
}

func normalizePersona(_ coresearch.Operator, value string) (string, error) {
	code := authconstants.PersonaCode(strings.TrimSpace(value))
	if !authhelpers.IsKnownPersona(code) {
		return "", ErrInvalidSearch
	}
	return string(code), nil
}

func normalizeTime(_ coresearch.Operator, value string) (string, error) {
	value, err := coreutils.NormalizeRFC3339UTC(value)
	if err != nil {
		return "", ErrInvalidSearch
	}
	return value, nil
}

func validateNameCursor(value string, invalid error) error {
	normalized, err := normalizeName(coresearch.OperatorEquals, value)
	if err != nil || coreutils.IsNotEqual(normalized, value) {
		return invalid
	}
	return nil
}

func validateStatusCursor(value string, invalid error) error {
	normalized, err := normalizeStatus(coresearch.OperatorEquals, value)
	if err != nil || coreutils.IsNotEqual(normalized, value) {
		return invalid
	}
	return nil
}

func SortFields() map[string]coresearch.CursorValueValidator {
	return map[string]coresearch.CursorValueValidator{
		searchfield.RoleID:    ValidateRoleCursor,
		searchfield.Name:      validateNameCursor,
		searchfield.Status:    validateStatusCursor,
		searchfield.CreatedAt: coresearch.ValidateTimeCursor,
		searchfield.UpdatedAt: coresearch.ValidateTimeCursor,
	}
}

func FilterFields() map[string]coresearch.FieldSpec {
	equality := coresearch.OperatorSet(coresearch.OperatorEquals, coresearch.OperatorNotEquals, coresearch.OperatorIn, coresearch.OperatorNotIn)
	return map[string]coresearch.FieldSpec{
		searchfield.RoleID:    {Operators: equality, Normalizer: normalizeID},
		searchfield.Name:      {Operators: coresearch.TextOperators(), Normalizer: normalizeName},
		searchfield.Status:    {Operators: equality, Normalizer: normalizeStatus},
		searchfield.Personas:  {Operators: coresearch.EqualityOperators(), Normalizer: normalizePersona},
		searchfield.CreatedAt: {Operators: coresearch.OperatorSet(coresearch.OperatorEquals, coresearch.OperatorNotEquals, coresearch.OperatorGreaterThan, coresearch.OperatorGTE, coresearch.OperatorLessThan, coresearch.OperatorLTE), Normalizer: normalizeTime},
		searchfield.UpdatedAt: {Operators: coresearch.OperatorSet(coresearch.OperatorEquals, coresearch.OperatorNotEquals, coresearch.OperatorGreaterThan, coresearch.OperatorGTE, coresearch.OperatorLessThan, coresearch.OperatorLTE), Normalizer: normalizeTime},
	}
}

func ValidateRoleCursor(value string, invalid error) error {
	id, err := uuid.Parse(value)
	if err != nil || coreutils.IsEqual(id, uuid.Nil) || coreutils.IsNotEqual(id.String(), value) || (id.Version() != 5 && id.Version() != 7) {
		return invalid
	}
	return nil
}
