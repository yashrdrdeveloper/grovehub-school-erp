package projectactivity

import (
	"regexp"
	"time"

	"grovehub/libs/core/utils"
	dto "grovehub/services/audit/internal/app/dto/projectactivity"
)

var operation = regexp.MustCompile("^[A-Z][A-Z0-9_.-]{0,127}$")

func ValidInput(input dto.Input) bool {
	return utils.ValidateUUID(input.EventID) == nil && utils.ValidateUUID(input.ActorID) == nil &&
		utils.ValidateUUID(input.ResourceID) == nil && operation.MatchString(input.Operation) &&
		(input.CorrelationID == nil || utils.ValidateUUID(*input.CorrelationID) == nil) &&
		!input.OccurredAt.IsZero() && !input.OccurredAt.After(time.Now().Add(5*time.Minute))
}

func ValidSearch(input dto.SearchInput) bool {
	return input.PageNumber >= 1 && input.PageNumber <= 10000 && input.RowSize >= 1 && input.RowSize <= 100
}
