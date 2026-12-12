package connection

import (
	"encoding/json"

	corerequest "grovehub/libs/core/request"
)

type ConnectionParams struct {
	ID string `json:"id" path:"id" normalize:"trim" validate:"notblank"`
}

type ConnectionActionParams struct {
	ID     string `json:"id" path:"id" normalize:"trim" validate:"notblank"`
	Action string `json:"action" path:"action" normalize:"trim" validate:"notblank,maxrunes=100"`
}

type OAuthProviderParams struct {
	Provider string `json:"provider" path:"provider" normalize:"trim,upper" validate:"notblank"`
}

type OAuthCallbackQuery struct {
	Code  string `query:"code" validate:"notblank"`
	State string `query:"state" validate:"notblank"`
}

type DirectionRequest struct {
	Direction string `json:"direction"`
}

type ActionRequest struct {
	Input json.RawMessage `json:"input"`
}

type CreateEndpointRequest struct {
	corerequest.Request
	// @Valid
	RequestBody CreateConnection `validate:"valid"`
}

type GetRequest struct {
	corerequest.Request
	// @Valid
	Params ConnectionParams `validate:"valid"`
}

type ListRequest struct{ corerequest.Request }

type DisconnectRequest struct {
	corerequest.Request
	// @Valid
	Params ConnectionParams `validate:"valid"`
}

type BeginOAuthRequest struct {
	corerequest.Request
	// @Valid
	Params ConnectionParams `validate:"valid"`
}

type RunTestRequest struct {
	corerequest.Request
	// @Valid
	Params ConnectionParams `validate:"valid"`
	// @Valid
	RequestBody DirectionRequest `validate:"valid"`
}

type ListTestsRequest struct {
	corerequest.Request
	// @Valid
	Params ConnectionParams `validate:"valid"`
}

type WatchRequest struct {
	corerequest.Request
	// @Valid
	Params ConnectionParams `validate:"valid"`
}

type ExecuteActionRequest struct {
	corerequest.Request
	// @Valid
	Params ConnectionActionParams `validate:"valid"`
	// @Valid
	RequestBody ActionRequest `validate:"valid"`
}

type ConfigureSystemMailSenderRequest struct {
	corerequest.Request
	// @Valid
	RequestBody ConfigureSystemMailSender `validate:"valid"`
}

type FinishOAuthRequest struct {
	corerequest.Request
	// @Valid
	Params OAuthProviderParams `validate:"valid"`
	// @Valid
	Query OAuthCallbackQuery `validate:"valid"`
}
