package constants

import (
	"net/http"

	coreerrors "grovehub/libs/core/errors"
)

var (
	InvalidRequest  = coreerrors.NewDefinition("SCHOOL_INTEGRATION_IDENTITY_REQUEST_INVALID", "Invalid Identity request", http.StatusBadRequest)
	OperationFailed = coreerrors.NewDefinition("SCHOOL_INTEGRATION_IDENTITY_OPERATION_FAILED", "Identity operation failed", http.StatusInternalServerError)
)
