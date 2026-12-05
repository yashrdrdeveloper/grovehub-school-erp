package errorcode

import (
	"net/http"

	coreerrors "grovehub/libs/core/errors"
)

var (
	ApprovalExpired           = coreerrors.NewDefinition("IDENTITY_APPROVAL_EXPIRED", "Approval request expired", http.StatusConflict)
	ApprovalPolicyUnavailable = coreerrors.NewDefinition("IDENTITY_APPROVAL_POLICY_UNAVAILABLE", "No eligible approval policy is configured", http.StatusConflict)
	ApprovalStateConflict     = coreerrors.NewDefinition("IDENTITY_APPROVAL_STATE_CONFLICT", "Approval state or version does not permit this operation", http.StatusConflict)
	ApprovalLastAdministrator = coreerrors.NewDefinition("IDENTITY_APPROVAL_LAST_ADMINISTRATOR", "At least one administrator must remain", http.StatusConflict)
)
