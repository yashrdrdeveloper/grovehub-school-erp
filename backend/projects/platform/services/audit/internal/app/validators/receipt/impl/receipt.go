package impl

import (
	coreannotation "grovehub/libs/core/annotation"
	coreerrors "grovehub/libs/core/errors"
	definitions "grovehub/services/audit/internal/app/constants/error"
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
	return coreannotation.ValidationRules[dto.Input]{MapDTOError: invalidDTO, Validate: helpers.ValidateWrite}
}

func (validator *ReceiptValidator) GetRules() coreannotation.ValidationRules[dto.GetParams] {
	return coreannotation.ValidationRules[dto.GetParams]{MapDTOError: invalidDTO, Validate: helpers.ValidateGet}
}

func (validator *ReceiptValidator) SearchRules() coreannotation.ValidationRules[dto.SearchInput] {
	return coreannotation.ValidationRules[dto.SearchInput]{MapDTOError: invalidDTO, Validate: helpers.ValidateSearch}
}

func invalidDTO(error) error {
	return coreerrors.NewError(definitions.ReceiptInvalid)
}
