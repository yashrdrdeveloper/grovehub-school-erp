package impl

import (
	coreannotation "grovehub/libs/core/annotation"
	dto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/validators/approval/helpers"
)

func (*Validator) GetRules() coreannotation.ValidationRules[dto.GetRequest] {
	return coreannotation.ValidationRules[dto.GetRequest]{Normalize: helpers.NormalizeGet}
}

func (*Validator) LifecycleRules() coreannotation.ValidationRules[dto.CreateLifecycle] {
	return coreannotation.ValidationRules[dto.CreateLifecycle]{Normalize: helpers.NormalizeLifecycle, Validate: helpers.ValidateLifecycle}
}

func (*Validator) PermissionRules() coreannotation.ValidationRules[dto.CreatePermissions] {
	return coreannotation.ValidationRules[dto.CreatePermissions]{Normalize: helpers.NormalizePermissions, Validate: helpers.ValidatePermissions}
}

func (*Validator) AssignmentRules() coreannotation.ValidationRules[dto.CreateAssignment] {
	return coreannotation.ValidationRules[dto.CreateAssignment]{Normalize: helpers.NormalizeAssignment, Validate: helpers.ValidateAssignment}
}

func (*Validator) DecisionRules() coreannotation.ValidationRules[dto.Review] {
	return coreannotation.ValidationRules[dto.Review]{Normalize: helpers.NormalizeDecision, Validate: helpers.ValidateDecision}
}

func (*Validator) VersionRules() coreannotation.ValidationRules[dto.VersionRequest] {
	return coreannotation.ValidationRules[dto.VersionRequest]{Normalize: helpers.NormalizeVersion}
}
