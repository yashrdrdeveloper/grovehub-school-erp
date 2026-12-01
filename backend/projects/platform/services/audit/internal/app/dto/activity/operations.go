package activity

import "grovehub/libs/core/request"

type SearchRequest struct {
	request.Request
	// @Valid
	RequestBody Search `validate:"valid"`
}
