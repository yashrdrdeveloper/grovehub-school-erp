package impl

import (
	coreannotation "grovehub/libs/core/annotation"
	dto "grovehub/services/identity/internal/app/dto/accountrole"
	"grovehub/services/identity/internal/app/validators/accountrole/helpers"
)

func (validator *AccountRoleValidator) GetRules() coreannotation.ValidationRules[dto.GetRequest] {
	return coreannotation.ValidationRules[dto.GetRequest]{Normalize: helpers.NormalizeGet}
}
