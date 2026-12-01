package receipt

import "grovehub/libs/core/request"

type WriteRequest struct {
	request.Request
	// @Valid
	Params Params `validate:"valid"`
	// @Valid
	RequestBody Input `validate:"valid"`
}

type GetRequest struct {
	request.Request
	// @Valid
	Params GetParams `validate:"valid"`
}

type SearchRequest struct {
	request.Request
	// @Valid
	Params Params `validate:"valid"`
	// @Valid
	RequestBody SearchInput `validate:"valid"`
}
