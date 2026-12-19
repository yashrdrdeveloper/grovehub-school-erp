package constants

import (
	"net/http"

	coreerrors "grovehub/libs/core/errors"
)

const MaxBodyBytes int64 = 1 << 20

var (
	InvalidRequest  = coreerrors.NewDefinition("SCHOOL_REGISTRY_TENANT_REQUEST_INVALID", "Invalid Registry tenant request", http.StatusBadRequest)
	OperationFailed = coreerrors.NewDefinition("SCHOOL_REGISTRY_TENANT_OPERATION_FAILED", "Registry tenant operation failed", http.StatusInternalServerError)
)
