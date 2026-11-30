package helpers

import (
	"strings"

	"grovehub/libs/core/utils"
	dto "grovehub/services/audit/internal/app/dto/replay"
	"grovehub/services/audit/internal/app/validators/replay/constants"
)

func Validate(input dto.Request) error {
	if utils.IsInvalidUUID(input.ProjectID) || utils.IsInvalidUUID(input.EventID) ||
		input.TenantID == "" || len(input.TenantID) > constants.MaxTenantBytes ||
		strings.TrimSpace(input.TenantID) != input.TenantID {
		return constants.ErrInvalid
	}
	if input.Apply && (input.OperatorLabel == "" ||
		len(input.OperatorLabel) > constants.MaxOperatorLabelBytes ||
		strings.TrimSpace(input.OperatorLabel) != input.OperatorLabel) {
		return constants.ErrInvalid
	}
	return nil
}
