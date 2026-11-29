package operator

import (
	"time"

	"grovehub/libs/core/utils"

	"grovehub/services/audit/internal/app/constants/operator"
	dto "grovehub/services/audit/internal/app/dto/operator"
	"grovehub/services/audit/internal/app/dto/producer"
	"grovehub/services/audit/internal/app/validators/operator/helpers"
)

func ValidID(value string) bool {
	return utils.ValidateUUID(value) == nil
}

func ValidSearch(input dto.SearchInput) bool {
	return input.PageNumber >= operator.MinPageNumber && input.PageNumber <= operator.MaxPageNumber &&
		input.RowSize >= operator.MinRowSize && input.RowSize <= operator.MaxRowSize
}


func validOccurrenceTime(value time.Time) bool {
	return !value.IsZero() && !value.After(time.Now().Add(5*time.Minute))
}

func validOptionalID(value *string) bool {
	return value == nil || ValidID(*value)
}

func ValidActivity(a producer.OperatorActivity) bool {
	return ValidID(a.EventID) && ValidID(a.ActorID) && ValidID(a.ResourceID) &&
		helpers.ValidOperation(a.Operation) && validOptionalID(a.CorrelationID) && validOccurrenceTime(a.OccurredAt)
}


