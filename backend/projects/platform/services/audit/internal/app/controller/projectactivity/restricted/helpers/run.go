package helpers

import (
	"net/http"

	"grovehub/libs/core/pipeline"
	"grovehub/libs/core/request"
	"grovehub/libs/platform/authorization"
	"grovehub/libs/platform/scope"
	controllerhelpers "grovehub/services/audit/internal/app/controller/helpers"
	definitions "grovehub/services/audit/internal/app/constants/error"
	"grovehub/services/audit/internal/app/controller/projectactivity/restricted/constants"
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
			Level: scope.Project,
			ProjectParam: constants.ProjectParam,
			Capability: permission,
		},
		Timeout: constants.RequestTimeout,
		MaxBodyBytes: constants.MaxBodyBytes,
		Invalid: definitions.ProjectActivityInvalid,
		Fallback: definitions.ProjectActivityUnavailable,
	}

	controllerhelpers.RunRestricted(writer, req, verifier, policy, config)
}
