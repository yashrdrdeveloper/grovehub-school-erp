package helpers

import (
	"grovehub/libs/core/utils"
	dto "grovehub/services/audit/internal/app/dto/replay"
	validationhelpers "grovehub/services/audit/internal/app/validators/helpers"
	"grovehub/services/audit/internal/app/validators/replay/constants"
)

func Validate(input dto.Request) error {
	if utils.IsInvalidUUID(input.ProjectID) || utils.IsInvalidUUID(input.EventID) ||
		!validationhelpers.ValidBoundedText(input.TenantID, constants.MaxTenantBytes) {
		return constants.ErrInvalid
	}
	if input.Apply && !validationhelpers.ValidBoundedText(input.OperatorLabel, constants.MaxOperatorLabelBytes) {
		return constants.ErrInvalid
	}
	return nil
}
