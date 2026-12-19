package constants

import (
	"net/http"

	coreerrors "grovehub/libs/core/errors"
)

var (
	InvalidRequest  = coreerrors.NewDefinition("SCHOOL_INTEGRATION_AUDIT_REQUEST_INVALID", "Invalid audit search", http.StatusBadRequest)
	OperationFailed = coreerrors.NewDefinition("SCHOOL_INTEGRATION_AUDIT_OPERATION_FAILED", "Audit operation failed", http.StatusInternalServerError)
)
