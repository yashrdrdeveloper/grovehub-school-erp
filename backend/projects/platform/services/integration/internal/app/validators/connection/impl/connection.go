package impl

import (
	coreannotation "grovehub/libs/core/annotation"
	errorcode "grovehub/services/integration/internal/app/constants/error"
	"grovehub/services/integration/internal/app/validators/connection"
	"grovehub/services/integration/internal/app/validators/connection/helpers"
)

type connectionValidator struct{}

var _ connection.ConnectionValidator = (*connectionValidator)(nil)

func NewConnectionValidator() connection.ConnectionValidator { return &connectionValidator{} }

func (v *connectionValidator) PairRules() coreannotation.ValidationRules[connection.PairInput] {
	return coreannotation.ValidationRules[connection.PairInput]{Validate: func(input connection.PairInput) error {
		if !helpers.ValidTenantID(input.TenantID) || !helpers.ValidID(input.ResourceID) {
			return errorcode.ErrInvalidConnection
		}
		return nil
	}}
}

func (v *connectionValidator) CreateRules() coreannotation.ValidationRules[connection.CreateInput] {
	return coreannotation.ValidationRules[connection.CreateInput]{Validate: func(input connection.CreateInput) error {
		if !helpers.ValidTenantID(input.TenantID) || !helpers.ValidID(input.Request.OwnerGID) {
			return errorcode.ErrInvalidConnection
		}
		return nil
	}}
}
