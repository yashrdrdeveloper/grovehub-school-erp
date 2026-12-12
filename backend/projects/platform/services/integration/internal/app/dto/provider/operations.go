package provider

import corerequest "grovehub/libs/core/request"

type ProviderParams struct {
	Provider string `json:"provider" path:"provider" validate:"notblank"`
}

type ListRequest struct{ corerequest.Request }

type GetRequest struct {
	corerequest.Request
	// @Valid
	Params ProviderParams `validate:"valid"`
}
