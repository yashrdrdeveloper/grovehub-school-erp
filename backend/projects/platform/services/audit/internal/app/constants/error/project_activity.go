package errorcode

import (
	"net/http"

	coreerrors "grovehub/libs/core/errors"
)

var (
	ProjectActivityInvalid     = coreerrors.NewDefinition("AUDIT_PROJECT_ACTIVITY_INVALID", "Invalid project activity", http.StatusBadRequest)
	ProjectActivityDenied      = coreerrors.NewDefinition("AUDIT_PROJECT_ACTIVITY_DENIED", "Access denied", http.StatusForbidden)
	ProjectActivityConflict    = coreerrors.NewDefinition("AUDIT_PROJECT_ACTIVITY_CONFLICT", "Conflicting occurrence", http.StatusConflict)
	ProjectActivityUnavailable = coreerrors.NewDefinition("AUDIT_PROJECT_ACTIVITY_UNAVAILABLE", "Audit storage unavailable", http.StatusServiceUnavailable)
)
