package helpers

import (
	"strings"

	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/utils"
	definitions "grovehub/services/audit/internal/app/constants/error"
	dto "grovehub/services/audit/internal/app/dto/receipt"
	"grovehub/services/audit/internal/app/helpers/pagination"
	validationhelpers "grovehub/services/audit/internal/app/validators/helpers"
	"grovehub/services/audit/internal/app/validators/receipt/constants"
)

func validText(value string, max int) bool {
	return validationhelpers.ValidBoundedText(value, max) && !strings.ContainsAny(value, constants.ForbiddenTextCharacters)
}

func ValidateWrite(input dto.Input) error {
	if utils.IsInvalidUUID(input.ExecutionID) ||
		!validText(input.ResourceType, constants.MaxResourceTypeBytes) ||
		!validText(input.ResourceID, constants.MaxResourceIDBytes) ||
		!validText(input.Operation, constants.MaxOperationBytes) ||
		input.PreviousVersion < 0 || input.OccurredAt.IsZero() ||
		(utils.IsNotNull(input.CorrelationID) && utils.IsInvalidUUID(*input.CorrelationID)) {
		return coreerrors.NewError(definitions.ReceiptInvalid)
	}
	return nil
}

func ValidateGet(input dto.GetParams) error {
	if utils.IsInvalidUUID(input.ExecutionID) {
		return coreerrors.NewError(definitions.ReceiptInvalid)
	}
	return nil
}

func ValidateSearch(input dto.SearchInput) error {
	if !pagination.IsValidPagination(input.PageNumber, input.RowSize) ||
		(utils.IsNotEmpty(input.ResourceType) && !validText(input.ResourceType, constants.MaxResourceTypeBytes)) ||
		(utils.IsNotEmpty(input.ResourceID) && !validText(input.ResourceID, constants.MaxResourceIDBytes)) ||
		(utils.IsNotEmpty(input.Operation) && !validText(input.Operation, constants.MaxOperationBytes)) {
		return coreerrors.NewError(definitions.ReceiptInvalid)
	}
	return nil
}

func InvalidDTO(error) error {
	return coreerrors.NewError(definitions.ReceiptInvalid)
}
