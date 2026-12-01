package helpers

import (
	"net/http"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/services/foundation/internal/app/controller/constants"
	"grovehub/services/foundation/internal/app/controller/person/restricted"
)

// Allow verifies platform workload authorization before the DTO is decoded.
func Allow(writer http.ResponseWriter, request *http.Request, next restricted.PersonController, capability string) bool {
	writer.Header().Set(constants.CacheControlHeader, constants.NoStore)

	if utils.IsNotNull(request) && utils.IsNotNull(next) {
		execution, err := scope.Require(request.Context(), scope.Target{Level: scope.Platform}, capability)
		if err == nil && scope.ValidateExecution(execution) == nil && utils.IsEqual(execution.PrincipalType, scope.Workload) {
			return true
		}
	}

	writer.WriteHeader(http.StatusForbidden)
	return false
}
