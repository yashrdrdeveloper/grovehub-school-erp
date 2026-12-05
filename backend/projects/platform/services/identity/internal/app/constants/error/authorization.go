package errorcode

import (
	"net/http"

	coreerrors "grovehub/libs/core/errors"
)

var (
	RBACNotFound = coreerrors.NewDefinition("IDENTITY_RBAC_NOT_FOUND", "Resource not found", http.StatusNotFound)
	RBACConflict = coreerrors.NewDefinition("IDENTITY_RBAC_CONFLICT", "Resource has changed or is not eligible", http.StatusConflict)
	Forbidden    = coreerrors.NewDefinition("IDENTITY_FORBIDDEN", "Access denied", http.StatusForbidden)
)
