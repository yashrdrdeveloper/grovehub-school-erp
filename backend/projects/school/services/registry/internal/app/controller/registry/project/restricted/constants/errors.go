package constants

import (
	"net/http"

	coreerrors "grovehub/libs/core/errors"
)

const MaxBodyBytes int64 = 1 << 20

var (
	InvalidRequest  = coreerrors.NewDefinition("SCHOOL_REGISTRY_PROJECT_REQUEST_INVALID", "Invalid Registry project request", http.StatusBadRequest)
	OperationFailed = coreerrors.NewDefinition("SCHOOL_REGISTRY_PROJECT_OPERATION_FAILED", "Registry project operation failed", http.StatusInternalServerError)
)
