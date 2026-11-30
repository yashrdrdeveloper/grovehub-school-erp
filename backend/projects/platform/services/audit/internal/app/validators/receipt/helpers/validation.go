package helpers

import (
	"strings"

	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/utils"
	definitions "grovehub/services/audit/internal/app/constants/error"
	dto "grovehub/services/audit/internal/app/dto/receipt"
	"grovehub/services/audit/internal/app/validators/receipt/constants"
)

func validText(value string, max int) bool {
	return value != "" && len(value) <= max &&
		strings.TrimSpace(value) == value && !strings.ContainsAny(value, "\x00\r\n\t")
}

func ValidateWrite(input dto.Input) error {
	if utils.IsInvalidUUID(input.ExecutionID) ||
		!validText(input.ResourceType, constants.MaxResourceTypeBytes) ||
		!validText(input.ResourceID, constants.MaxResourceIDBytes) ||
		!validText(input.Operation, constants.MaxOperationBytes) ||
		input.PreviousVersion < 0 || input.OccurredAt.IsZero() ||
		(input.CorrelationID != nil && utils.IsInvalidUUID(*input.CorrelationID)) {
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
	if input.PageNumber < 1 || input.PageNumber > constants.MaxPageNumber ||
		input.RowSize < 1 || input.RowSize > constants.MaxRowSize ||
		(input.ResourceType != "" && !validText(input.ResourceType, constants.MaxResourceTypeBytes)) ||
		(input.ResourceID != "" && !validText(input.ResourceID, constants.MaxResourceIDBytes)) ||
		(input.Operation != "" && !validText(input.Operation, constants.MaxOperationBytes)) {
		return coreerrors.NewError(definitions.ReceiptInvalid)
	}
	return nil
}
