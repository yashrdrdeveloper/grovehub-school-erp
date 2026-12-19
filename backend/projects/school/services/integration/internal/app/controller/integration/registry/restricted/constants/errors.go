package constants

import (
	"net/http"

	coreerrors "grovehub/libs/core/errors"
)

var (
	InvalidRequest  = coreerrors.NewDefinition("SCHOOL_INTEGRATION_REGISTRY_REQUEST_INVALID", "Invalid Registry request", http.StatusBadRequest)
	OperationFailed = coreerrors.NewDefinition("SCHOOL_INTEGRATION_REGISTRY_OPERATION_FAILED", "Registry operation failed", http.StatusInternalServerError)
)
