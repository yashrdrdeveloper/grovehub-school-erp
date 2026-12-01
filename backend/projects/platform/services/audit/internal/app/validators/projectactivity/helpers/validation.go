package helpers

import (
	"regexp"
	"time"

	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/utils"
	definitions "grovehub/services/audit/internal/app/constants/error"
	"grovehub/services/audit/internal/app/helpers/pagination"
	dto "grovehub/services/audit/internal/app/dto/projectactivity"
	"grovehub/services/audit/internal/app/validators/projectactivity/constants"
)

var operation = regexp.MustCompile(constants.OperationPattern)

func ValidInput(input dto.Input) bool {
	return utils.ValidateUUID(input.EventID) == nil && utils.ValidateUUID(input.ActorID) == nil &&
		utils.ValidateUUID(input.ResourceID) == nil && operation.MatchString(input.Operation) &&
		(input.CorrelationID == nil || utils.ValidateUUID(*input.CorrelationID) == nil) &&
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
