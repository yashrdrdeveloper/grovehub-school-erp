package helpers

import (
	"regexp"
	"time"

	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/utils"
	definitions "grovehub/services/audit/internal/app/constants/error"
	dto "grovehub/services/audit/internal/app/dto/projectactivity"
	"grovehub/services/audit/internal/app/helpers/pagination"
	validationhelpers "grovehub/services/audit/internal/app/validators/helpers"
	"grovehub/services/audit/internal/app/validators/projectactivity/constants"
)

var operation = regexp.MustCompile(constants.OperationPattern)

func ValidInput(input dto.Input) bool {
	return utils.IsValidUUID(input.EventID) && utils.IsValidUUID(input.ActorID) &&
		utils.IsValidUUID(input.ResourceID) && operation.MatchString(input.Operation) &&
		validationhelpers.ValidNullableIDs(input.CorrelationID) &&
		!input.OccurredAt.IsZero() && !input.OccurredAt.After(time.Now().Add(constants.MaxFutureSkew))
}

func ValidSearch(input dto.SearchInput) bool {
	return pagination.IsValidPagination(input.PageNumber, input.RowSize)
}

func InvalidDTO(error) error {
	return coreerrors.NewError(definitions.ProjectActivityInvalid)
}

func ValidateWrite(input dto.Input) error {
	if !ValidInput(input) {
		return InvalidDTO(nil)
	}

	return nil
}

func ValidateSearch(input dto.SearchInput) error {
	if !ValidSearch(input) {
		return InvalidDTO(nil)
	}

	return nil
}
