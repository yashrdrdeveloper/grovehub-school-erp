package impl

import (
	coreannotation "grovehub/libs/core/annotation"
	dto "grovehub/services/identity/internal/app/dto/role"
	"grovehub/services/identity/internal/app/validators/role/helpers"
)

func (validator *RoleValidator) UpdateMetadataRules() coreannotation.ValidationRules[dto.UpdateMetadata] {
	return coreannotation.ValidationRules[dto.UpdateMetadata]{
		Normalize: helpers.NormalizeUpdateMetadata,
		Validate:  helpers.ValidateUpdateMetadata,
	}
}
