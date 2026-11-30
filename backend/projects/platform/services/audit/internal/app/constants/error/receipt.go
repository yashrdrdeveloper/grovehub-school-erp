package errorcode

import (
	"net/http"

	coreerrors "grovehub/libs/core/errors"
)

var (
	ReceiptInvalid     = coreerrors.NewDefinition("AUDIT_RECEIPT_INVALID", "Invalid receipt", http.StatusBadRequest)
	ReceiptDenied      = coreerrors.NewDefinition("AUDIT_RECEIPT_DENIED", "Access denied", http.StatusForbidden)
	ReceiptConflict    = coreerrors.NewDefinition("AUDIT_RECEIPT_CONFLICT", "Receipt conflict", http.StatusConflict)
	ReceiptNotFound    = coreerrors.NewDefinition("AUDIT_RECEIPT_NOT_FOUND", "Receipt not found", http.StatusNotFound)
	ReceiptUnavailable = coreerrors.NewDefinition("AUDIT_RECEIPT_UNAVAILABLE", "Receipt storage unavailable", http.StatusServiceUnavailable)
)
