package mail

import "grovehub/libs/core/request"

// SearchHTTPRequest binds the existing diagnostic body to the generated HTTP transport.
type SearchHTTPRequest struct {
	request.Request
	// @Valid
	RequestBody SearchRequest `validate:"valid"`
}
