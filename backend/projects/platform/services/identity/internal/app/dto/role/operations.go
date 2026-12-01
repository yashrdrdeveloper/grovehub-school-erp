package role

import (
	"grovehub/libs/core/request"
	"grovehub/libs/core/search"
)

type ByID struct {
	RoleID string `path:"roleId" json:"roleId"`
}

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

type PreviewRequest struct {
	request.Request
	// @Valid
	Params ByID `validate:"valid"`
	// @Valid
	RequestBody PreviewPermissions `validate:"valid"`
}

type CreateRequest struct {
	request.Request
	// @Valid
	RequestBody CreateDraft `validate:"valid"`
}

type UpdateRequest struct {
	request.Request
	// @Valid
	Params ByID `validate:"valid"`
	// @Valid
	RequestBody UpdateMetadata `validate:"valid"`
}
