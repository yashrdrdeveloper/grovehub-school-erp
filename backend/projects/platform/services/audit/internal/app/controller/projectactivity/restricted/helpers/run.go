package helpers

import (
	"net/http"

	"grovehub/libs/core/pipeline"
	"grovehub/libs/core/request"
	"grovehub/libs/platform/authorization"
	"grovehub/libs/platform/scope"
	definitions "grovehub/services/audit/internal/app/constants/error"
	fields "grovehub/services/audit/internal/app/constants/search"
	controllerconstants "grovehub/services/audit/internal/app/controller/constants"
	"grovehub/services/audit/internal/app/controller/contracts"
	controllerhelpers "grovehub/services/audit/internal/app/controller/helpers"
	"grovehub/services/audit/internal/app/controller/projectactivity/restricted/constants"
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
			Level:        scope.Project,
			ProjectParam: fields.ProjectID,
			Capability:   permission,
		},
		Timeout:      controllerconstants.RequestTimeout,
		MaxBodyBytes: constants.MaxBodyBytes,
		Invalid:      definitions.ProjectActivityInvalid,
		Fallback:     definitions.ProjectActivityUnavailable,
	}

	controllerhelpers.RunRestricted(writer, req, verifier, policy, config)
}
