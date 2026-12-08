package accountrole

import (
	"grovehub/libs/core/request"
)

type GetRequest struct {
	request.Request
	// @Valid
	Params ByID `validate:"valid"`
}

type PreviewRequest struct {
	request.Request
	// @Valid
	Params ByID `validate:"valid"`
	// @Valid
	RequestBody Replace `validate:"valid"`
}
