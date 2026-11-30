package receipt

import (
	coreannotation "grovehub/libs/core/annotation"
	dto "grovehub/services/audit/internal/app/dto/receipt"
)

type ReceiptValidator interface {
	WriteRules() coreannotation.ValidationRules[dto.Input]
	GetRules() coreannotation.ValidationRules[dto.GetParams]
	SearchRules() coreannotation.ValidationRules[dto.SearchInput]
}
