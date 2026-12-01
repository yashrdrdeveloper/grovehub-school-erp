package helpers

import (
	"errors"
	"strings"

	"github.com/google/uuid"

	coresearch "grovehub/libs/core/search"
	coreutils "grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/constants/searchfield"
	"grovehub/services/identity/internal/app/entity"
	validationlimits "grovehub/services/identity/internal/app/validators/constants"
)

var errInvalidSearch = errors.New("invalid account search")

func normalizeUUID(_ coresearch.Operator, value string) (string, error) {
	parsed, err := uuid.Parse(value)
	if err != nil {
		return "", errInvalidSearch
	}
	return parsed.String(), nil
}

func normalizeText(_ coresearch.Operator, value string) (string, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	if coreutils.IsEmpty(value) {
		return "", errInvalidSearch
	}
	return value, nil
}

func normalizeStatus(_ coresearch.Operator, value string) (string, error) {
	status := entity.AccountStatus(strings.ToUpper(strings.TrimSpace(value)))
	switch status {
	case entity.Active, entity.PendingSetup, entity.Suspended, entity.Deactivated:
		return string(status), nil
	default:
		return "", errInvalidSearch
	}
}

func normalizeTime(_ coresearch.Operator, value string) (string, error) {
	normalized, err := coreutils.NormalizeRFC3339UTC(value)
	if err != nil {
		return "", errInvalidSearch
	}
	return normalized, nil
}

func sortFields() map[string]coresearch.CursorValueValidator {
	return map[string]coresearch.CursorValueValidator{
		searchfield.CreatedAt: coresearch.ValidateTimeCursor,
		searchfield.UpdatedAt: coresearch.ValidateTimeCursor,
		searchfield.AccountID: coresearch.ValidateUUIDv7Cursor,
		searchfield.Status:    coresearch.ValidateNonEmptyCursor,
		searchfield.Username:  validateUsernameCursor,
	}
}

func validateUsernameCursor(value string, invalid error) error {
	if coreutils.IsNotEqual(value, strings.ToLower(value)) {
		return invalid
	}
	return nil
}

func filterFields() map[string]coresearch.FieldSpec {
	return map[string]coresearch.FieldSpec{
		searchfield.AccountID:     {Operators: coresearch.EqualityOperators(), Normalizer: normalizeUUID},
		searchfield.PersonGID:     {Operators: coresearch.EqualityOperators(), Normalizer: normalizeUUID},
		searchfield.Username:      {Operators: coresearch.TextOperators(), Normalizer: normalizeText},
		searchfield.Email:         {Operators: coresearch.TextOperators(), Normalizer: normalizeText},
		searchfield.Status:        {Operators: coresearch.EqualityOperators(), Normalizer: normalizeStatus},
		searchfield.PrimaryRoleID: {Operators: coresearch.EqualityOperators(), Normalizer: normalizeRoleID},
		searchfield.CreatedAt:     {Operators: coresearch.TimeOperators(), Normalizer: normalizeTime},
		searchfield.UpdatedAt:     {Operators: coresearch.TimeOperators(), Normalizer: normalizeTime},
	}
}

func normalizeRoleID(_ coresearch.Operator, value string) (string, error) {
	id, err := uuid.Parse(value)
	if err != nil || coreutils.IsEqual(id, uuid.Nil) {
		return "", errInvalidSearch
	}
	return id.String(), nil
}

// NormalizeSearch validates all public search keys, values, sorts and cursors.
func NormalizeSearch(request coresearch.Request) (coresearch.Query[string], error) {
	terms, err := coresearch.NormalizeSearchTerms(request.SearchText, validationlimits.MaxSearchTextLength, validationlimits.MaxSearchTerms, errInvalidSearch)
	if err != nil {
		return coresearch.Query[string]{}, err
	}
	page, rows, offset, err := coresearch.ResolvePage(request.PageInfo, errInvalidSearch)
	if err != nil {
		return coresearch.Query[string]{}, err
	}
	sorts := sortFields()
	ordered, err := coresearch.NormalizeSorts(request.Sort, coresearch.QuerySort{
		Field:     searchfield.CreatedAt,
		Direction: coresearch.DirectionDescending,
	}, sorts, validationlimits.MaxSortFields, errInvalidSearch)
	if err != nil {
		return coresearch.Query[string]{}, err
	}
	filters, err := coresearch.NormalizeFilters(request.Filters, filterFields(), validationlimits.MaxFilters, validationlimits.MaxFilterValues, errInvalidSearch)
	if err != nil {
		return coresearch.Query[string]{}, err
	}
	cursor, err := coresearch.NormalizeMultiCursor(request.PageInfo.Cursor, ordered, sorts, coresearch.ValidateUUIDv7Cursor, errInvalidSearch)
	if err != nil {
		return coresearch.Query[string]{}, err
	}
	if err := coresearch.ValidatePageCursor(request.PageInfo, page, rows, errInvalidSearch); err != nil {
		return coresearch.Query[string]{}, err
	}
	if request.PageInfo.PageNumber == 0 {
		page = 0
	}
	return coresearch.Query[string]{
		SearchTerms:    terms,
		Filters:        filters,
		Sort:           ordered[0],
		SecondarySorts: ordered[1:],
		Cursor:         cursor,
		Limit:          rows,
		PageNumber:     page,
		Offset:         offset,
	}, nil
}
