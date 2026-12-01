package helpers

import (
	"net/http"

	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/pipeline"
	"grovehub/libs/core/request"
	"grovehub/libs/platform/authorization"
	"grovehub/libs/platform/scope"
	definitions "grovehub/services/audit/internal/app/constants/error"
	controllerhelpers "grovehub/services/audit/internal/app/controller/helpers"
	"grovehub/services/audit/internal/app/controller/receipt/restricted/constants"
)

func Run[Q request.Contract, R any](
	writer http.ResponseWriter,
	req *http.Request,
	verifier authorization.Verifier,
	permission string,
	config pipeline.StructConfig[Q, R],
) {
	policy := controllerhelpers.RestrictedPolicy{
		Route: authorization.RoutePolicy{
			Level: scope.Tenant,
			ProjectParam: constants.ProjectParam,
			Capability: permission,
			TenantParam: constants.TenantParam,
			// Evidence remains available after tenant disablement.
			// Live exact grants are still mandatory.
			AllowInactiveTarget: true,
		},
		Timeout: constants.RequestTimeout,
		MaxBodyBytes: constants.MaxBodyBytes,
		Invalid: constants.Invalid,
		Fallback: constants.Unavailable,
	}

	// Preserve the domain error for a well-formed body with invalid field values.
	config.Rules.MapDTOError = func(error) error {
		return coreerrors.NewError(definitions.ReceiptInvalid)
	}
	controllerhelpers.RunRestricted(writer, req, verifier, policy, config)
}
