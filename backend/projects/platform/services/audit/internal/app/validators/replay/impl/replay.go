package impl

import (
	coreannotation "grovehub/libs/core/annotation"
	dto "grovehub/services/audit/internal/app/dto/replay"
	"grovehub/services/audit/internal/app/validators/replay"
	"grovehub/services/audit/internal/app/validators/replay/helpers"
)

// @Validator
type ReplayValidator struct{}

var _ replay.ReplayValidator = (*ReplayValidator)(nil)

func New() replay.ReplayValidator {
	return &ReplayValidator{}
}

func (validator *ReplayValidator) ReplayRules() coreannotation.ValidationRules[dto.Request] {
	return coreannotation.ValidationRules[dto.Request]{
		MapDTOError: helpers.InvalidDTO,
		Validate:    helpers.Validate,
	}
}
