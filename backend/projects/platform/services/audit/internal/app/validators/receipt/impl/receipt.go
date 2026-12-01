package impl

import (
	coreannotation "grovehub/libs/core/annotation"
	dto "grovehub/services/audit/internal/app/dto/receipt"
	"grovehub/services/audit/internal/app/validators/receipt"
	"grovehub/services/audit/internal/app/validators/receipt/helpers"
)

// @Validator
type ReceiptValidator struct{}

var _ receipt.ReceiptValidator = (*ReceiptValidator)(nil)

func New() receipt.ReceiptValidator {
	return &ReceiptValidator{}
}

func (validator *ReceiptValidator) WriteRules() coreannotation.ValidationRules[dto.Input] {
	return coreannotation.ValidationRules[dto.Input]{
		MapDTOError: helpers.InvalidDTO,
		Validate:    helpers.ValidateWrite,
	}
}

func (validator *ReceiptValidator) GetRules() coreannotation.ValidationRules[dto.GetParams] {
	return coreannotation.ValidationRules[dto.GetParams]{
		MapDTOError: helpers.InvalidDTO,
		Validate:    helpers.ValidateGet,
	}
}

func (validator *ReceiptValidator) SearchRules() coreannotation.ValidationRules[dto.SearchInput] {
	return coreannotation.ValidationRules[dto.SearchInput]{
		MapDTOError: helpers.InvalidDTO,
		Validate:    helpers.ValidateSearch,
	}
}
