package helpers

import (
	"net/http"

	corehttp "grovehub/libs/core/http"
	"grovehub/libs/core/pipeline"
	"grovehub/libs/core/request"
	"grovehub/libs/core/utils"
	"grovehub/services/foundation/internal/app/controller/constants"
)

// Run retains the typed REST pipeline and applies a bounded request body and strict query handling.
func Run[Q request.Contract, R any](writer http.ResponseWriter, req *http.Request, config pipeline.StructConfig[Q, R]) {
	config.StrictQuery = true
	config.Decode = func(req *http.Request, destination any) error {
		if utils.IsNotNull(req.Body) {
			req.Body = http.MaxBytesReader(writer, req.Body, constants.MaxBodyBytes)
		}
		return corehttp.DecodeStrictJSON(req, destination)
	}

	pipeline.RunStruct(writer, req, config)
}
