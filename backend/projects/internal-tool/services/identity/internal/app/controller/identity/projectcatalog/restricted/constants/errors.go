package constants

import (
	"net/http"

	coreerrors "grovehub/libs/core/errors"
)

const MaxBodyBytes int64 = 1 << 20

var (
	InvalidRequest  = coreerrors.NewDefinition("SCHOOL_IDENTITY_CATALOG_REQUEST_INVALID", "Invalid Identity project catalog request", http.StatusBadRequest)
	OperationFailed = coreerrors.NewDefinition("SCHOOL_IDENTITY_CATALOG_OPERATION_FAILED", "Identity project catalog operation failed", http.StatusInternalServerError)
)
