package helpers

import errorcode "grovehub/services/integration/internal/app/constants/error"

// Canonical connection service errors are shared by independent operations.
var (
	ErrInvalidConnection  = errorcode.ErrInvalidConnection
	ErrConnectionNotReady = errorcode.ErrConnectionNotReady
	ErrOAuthUnavailable   = errorcode.ErrOAuthUnavailable
	ErrOAuthInvalid       = errorcode.ErrOAuthInvalid
	ErrConnectionInactive = errorcode.ErrConnectionInactive
	ErrPushUnavailable    = errorcode.ErrPushUnavailable
	ErrForbidden          = errorcode.ErrForbidden
)
