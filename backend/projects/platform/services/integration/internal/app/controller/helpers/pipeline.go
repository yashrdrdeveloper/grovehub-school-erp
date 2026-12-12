package helpers

import (
	"net/http"

	coreerrors "grovehub/libs/core/errors"
	corepipeline "grovehub/libs/core/pipeline"
	corerequest "grovehub/libs/core/request"
	integrationerrors "grovehub/services/integration/internal/app/constants/error"
)

var (
	invalidRequest  = coreerrors.NewDefinition(integrationerrors.Invalid.Code(), integrationerrors.Invalid.Message(), http.StatusBadRequest)
	internalFailure = coreerrors.NewDefinition(integrationerrors.Failed.Code(), integrationerrors.Failed.Message(), http.StatusInternalServerError)
)

// RunStruct applies Integration's ordinary REST error definitions and strict
// query policy while delegating request work to the shared Core pipeline.
func RunStruct[Request corerequest.Contract, Response any](
	writer http.ResponseWriter,
	request *http.Request,
	config corepipeline.StructConfig[Request, Response],
) {
	config.StrictQuery = true
	config.InvalidParams = invalidRequest
	config.InvalidQuery = invalidRequest
	config.InvalidRequestBody = invalidRequest
	config.Fallback = internalFailure
	corepipeline.RunStruct(writer, request, config)
}
