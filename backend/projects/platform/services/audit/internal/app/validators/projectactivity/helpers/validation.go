package helpers

import (
	"regexp"
	"time"

	"grovehub/libs/core/utils"
	"grovehub/services/audit/internal/app/constants/pagination"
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
	return pagination.Valid(input.PageNumber, input.RowSize)
}
