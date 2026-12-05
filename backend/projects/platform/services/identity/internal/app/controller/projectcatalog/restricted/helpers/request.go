package helpers

import (
	"net/http"

	corehttp "grovehub/libs/core/http"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/controller/constants"
)

// ValidRequest requires the exact restricted POST path and no query string.
func ValidRequest(request *http.Request, path string) bool {
	return utils.IsEqual(request.Method, http.MethodPost) &&
		utils.IsEqual(request.URL.Path, path) &&
		utils.IsEmpty(request.URL.RawPath) &&
		utils.IsEmpty(request.URL.RawQuery) && !request.URL.ForceQuery
}

// DecodeRequest limits the body before strict JSON decoding.
// Call only after the owning workload and dependency checks succeed.
func DecodeRequest[Request any](writer http.ResponseWriter, request *http.Request) (Request, error) {
	var input Request
	request.Body = http.MaxBytesReader(writer, request.Body, constants.MaxCatalogBodyBytes)
	if err := corehttp.DecodeStrictJSON(request, &input); err != nil {
		return input, err
	}
	return input, nil
}
