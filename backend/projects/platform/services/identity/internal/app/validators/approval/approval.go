package approval

import (
	coreannotation "grovehub/libs/core/annotation"
	coresearch "grovehub/libs/core/search"
	dto "grovehub/services/identity/internal/app/dto/approval"
)

// Validator normalizes approval search requests before repository access.
type Validator interface {
	GetRules() coreannotation.ValidationRules[dto.GetRequest]
	LifecycleRules() coreannotation.ValidationRules[dto.CreateLifecycle]
	PermissionRules() coreannotation.ValidationRules[dto.CreatePermissions]
	AssignmentRules() coreannotation.ValidationRules[dto.CreateAssignment]
	DecisionRules() coreannotation.ValidationRules[dto.Review]
	VersionRules() coreannotation.ValidationRules[dto.VersionRequest]
	NormalizeSearch(request coresearch.Request) (coresearch.Query[string], error)
}
