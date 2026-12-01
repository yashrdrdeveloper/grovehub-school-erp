package account

import (
	"grovehub/libs/core/request"
	"grovehub/libs/core/search"
)

type CreateRequest struct {
	request.Request
	// @Valid
	RequestBody Create `validate:"valid"`
}

type SetupRequest struct {
	request.Request
	// @Valid
	RequestBody Setup `validate:"valid"`
}

type UpdateRequest struct {
	request.Request
	// @Valid
	Params ByID `validate:"valid"`
	// @Valid
	RequestBody Update `validate:"valid"`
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

type RolesRequest struct {
	request.Request
}
