package projectcatalog

import (
	corerequest "grovehub/libs/core/request"
	"grovehub/services/identity/client/projectcatalog"
)

type RegisterRequest struct {
	corerequest.Request
	// @Valid
	RequestBody projectcatalog.Request `validate:"valid"`
}

type ActivateRequest struct {
	corerequest.Request
	// @Valid
	RequestBody projectcatalog.ActivationRequest `validate:"valid"`
}

type EntitlementRequest struct {
	corerequest.Request
	// @Valid
	RequestBody projectcatalog.EntitlementRequest `validate:"valid"`
}

type ProvisionRequest struct {
	corerequest.Request
	// @Valid
	RequestBody projectcatalog.ProvisionRequest `validate:"valid"`
}
