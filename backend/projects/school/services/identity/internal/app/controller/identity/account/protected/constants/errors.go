package constants

import (
	"net/http"

	coreerrors "grovehub/libs/core/errors"
)

const MaxBodyBytes int64 = 1 << 20

var (
	InvalidRequest  = coreerrors.NewDefinition("SCHOOL_IDENTITY_ACCOUNT_REQUEST_INVALID", "Invalid Identity account request", http.StatusBadRequest)
	OperationFailed = coreerrors.NewDefinition("SCHOOL_IDENTITY_ACCOUNT_OPERATION_FAILED", "Identity account operation failed", http.StatusInternalServerError)
)
