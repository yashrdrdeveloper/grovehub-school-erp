package helpers

import (
	"strings"

	"github.com/google/uuid"

	coresearch "grovehub/libs/core/search"
	coreutils "grovehub/libs/core/utils"
	kind "grovehub/services/identity/internal/app/constants/approval"
	searchfield "grovehub/services/identity/internal/app/constants/search"
	approvalhelpers "grovehub/services/identity/internal/app/helpers/approval"

	apperrors "grovehub/services/identity/internal/app/constants/error"
	validationlimits "grovehub/services/identity/internal/app/validators/constants"
)

func normalizeID(_ coresearch.Operator, value string) (string, error) {
	id, err := uuid.Parse(value)
	if err != nil || coreutils.IsEqual(id, uuid.Nil) {
		return "", apperrors.ErrInvalidApprovalRequest
	}
	return id.String(), nil
}

func normalizeKind(_ coresearch.Operator, value string) (string, error) {
	if !approvalhelpers.IsKnownRequestType(kind.RequestType(value)) {
		return "", apperrors.ErrInvalidApprovalRequest
	}
	return value, nil
}

func normalizeStatus(_ coresearch.Operator, value string) (string, error) {
	switch kind.Status(value) {
	case kind.Pending, kind.Approved, kind.Rejected, kind.Cancelled, kind.Expired, kind.Applied, kind.Failed, kind.Stale:
		return value, nil
	default:
		return "", apperrors.ErrInvalidApprovalRequest
	}
}

func normalizeTime(_ coresearch.Operator, value string) (string, error) {
	return coreutils.NormalizeRFC3339UTC(value)
}

func cursorValidator(normalize coresearch.ValueNormalizer) coresearch.CursorValueValidator {
	return func(value string, invalid error) error {
		normalized, err := normalize(coresearch.OperatorEquals, value)
		if err != nil || coreutils.IsNotEqual(normalized, value) {
			return invalid
		}
		return nil
	}
}

func NormalizeSearch(request coresearch.Request) (coresearch.Query[string], error) {
	if strings.ContainsRune(request.SearchText, 0) {
		return coresearch.Query[string]{}, apperrors.ErrInvalidApprovalRequest
	}
	terms, err := coresearch.NormalizeSearchTerms(request.SearchText, validationlimits.MaxSearchTextLength, validationlimits.MaxSearchTerms, apperrors.ErrInvalidApprovalRequest)
	if err != nil {
		return coresearch.Query[string]{}, err
	}
	page, rows, offset, err := coresearch.ResolvePage(request.PageInfo, apperrors.ErrInvalidApprovalRequest)
	if err != nil {
		return coresearch.Query[string]{}, err
	}
	sorts := map[string]coresearch.CursorValueValidator{
		searchfield.RequestID: cursorValidator(normalizeID), searchfield.RequestType: cursorValidator(normalizeKind), searchfield.Status: cursorValidator(normalizeStatus),
		searchfield.CreatedAt: coresearch.ValidateTimeCursor, searchfield.UpdatedAt: coresearch.ValidateTimeCursor, searchfield.ExpiresAt: coresearch.ValidateTimeCursor,
	}
	ordered, err := coresearch.NormalizeSorts(request.Sort, coresearch.QuerySort{Field: searchfield.CreatedAt, Direction: coresearch.DirectionDescending}, sorts, validationlimits.MaxSortFields, apperrors.ErrInvalidApprovalRequest)
	if err != nil {
		return coresearch.Query[string]{}, err
	}
	equality := coresearch.OperatorSet(coresearch.OperatorEquals, coresearch.OperatorNotEquals, coresearch.OperatorIn, coresearch.OperatorNotIn)
	fields := map[string]coresearch.FieldSpec{
		searchfield.RequestID:   {Operators: equality, Normalizer: normalizeID},
		searchfield.RequestType: {Operators: equality, Normalizer: normalizeKind},
		searchfield.Status:      {Operators: equality, Normalizer: normalizeStatus},
		searchfield.CreatedAt:   {Operators: coresearch.TimeOperators(), Normalizer: normalizeTime},
		searchfield.UpdatedAt:   {Operators: coresearch.TimeOperators(), Normalizer: normalizeTime},
		searchfield.ExpiresAt:   {Operators: coresearch.TimeOperators(), Normalizer: normalizeTime},
	}
	filters, err := coresearch.NormalizeFilters(request.Filters, fields, validationlimits.MaxFilters, validationlimits.MaxFilterValues, apperrors.ErrInvalidApprovalRequest)
	if err != nil {
		return coresearch.Query[string]{}, err
	}
	cursor, err := coresearch.NormalizeMultiCursor(request.PageInfo.Cursor, ordered, sorts, cursorValidator(normalizeID), apperrors.ErrInvalidApprovalRequest)
	if err != nil {
		return coresearch.Query[string]{}, err
	}
	if err := coresearch.ValidatePageCursor(request.PageInfo, page, rows, apperrors.ErrInvalidApprovalRequest); err != nil {
		return coresearch.Query[string]{}, err
	}
	if request.PageInfo.PageNumber == 0 {
		page = 0
	}
	return coresearch.Query[string]{SearchTerms: terms, Filters: filters, Sort: ordered[0], SecondarySorts: ordered[1:], Cursor: cursor, Limit: rows, PageNumber: page, Offset: offset}, nil
}
