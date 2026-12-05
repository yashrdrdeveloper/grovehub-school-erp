package helpers

import (
	"net/http"

	"grovehub/libs/core/pipeline"
	"grovehub/libs/core/request"
	"grovehub/libs/platform/authorization"
	"grovehub/libs/platform/scope"
	fields "grovehub/services/audit/internal/app/constants/search"
	definitions "grovehub/services/audit/internal/app/constants/error"
	controllerconstants "grovehub/services/audit/internal/app/controller/constants"
	"grovehub/services/audit/internal/app/controller/contracts"
	controllerhelpers "grovehub/services/audit/internal/app/controller/helpers"
	"grovehub/services/audit/internal/app/controller/receipt/restricted/constants"
	validationhelpers "grovehub/services/audit/internal/app/validators/receipt/helpers"
)

func Run[Q request.Contract, R any](
	writer http.ResponseWriter,
	req *http.Request,
	verifier authorization.Verifier,
	permission string,
	config pipeline.StructConfig[Q, R],
) {
	policy := contracts.RestrictedPolicy{
		Route: authorization.RoutePolicy{
			Level:        scope.Tenant,
			ProjectParam: fields.ProjectID,
			Capability:   permission,
			TenantParam:  fields.TenantID,
			// Evidence remains available after tenant disablement.
			// Live exact grants are still mandatory.
			AllowInactiveTarget: true,
		},
		Timeout:      controllerconstants.RequestTimeout,
		MaxBodyBytes: constants.MaxBodyBytes,
		Invalid:      definitions.ReceiptInvalid,
		Fallback:     definitions.ReceiptUnavailable,
	}

	// Preserve the domain error for a well-formed body with invalid field values.
	config.Rules.MapDTOError = validationhelpers.InvalidDTO
	controllerhelpers.RunRestricted(writer, req, verifier, policy, config)
}
