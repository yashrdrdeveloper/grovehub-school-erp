package approval

import (
	"grovehub/libs/core/request"
	"grovehub/libs/core/search"
)

type GetRequest struct {
	request.Request
	// @Valid
	Params ByID `validate:"valid"`
}

type SearchRequest struct {
	request.Request
	// @Valid
	RequestBody search.Request `validate:"valid"`
}

type CountRequest struct {
	request.Request
}

type LifecycleRequest struct {
	request.Request
	// @Valid
	RequestBody CreateLifecycle `validate:"valid"`
}

type PermissionRequest struct {
	request.Request
	// @Valid
	RequestBody CreatePermissions `validate:"valid"`
}

type AssignmentRequest struct {
	request.Request
	// @Valid
	RequestBody CreateAssignment `validate:"valid"`
}

type DecisionRequest struct {
	request.Request
	// @Valid
	Params ByID `validate:"valid"`
	// @Valid
	RequestBody DecisionBody `validate:"valid"`
}

type VersionRequest struct {
	request.Request
	// @Valid
	Params ByID `validate:"valid"`
	// @Valid
	RequestBody VersionBody `validate:"valid"`
}
