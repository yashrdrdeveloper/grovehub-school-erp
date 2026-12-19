package constants

import (
	"net/http"

	coreerrors "grovehub/libs/core/errors"
)

const (
	RefreshCookiePath   = "/school/public/identity/auth/refresh"
	AccessCookieMaxAge  = 900
	RefreshCookieMaxAge = 2592000
	CSRFHeader          = "X-CSRF-Token"
)

var InvalidRequest = coreerrors.NewDefinition("school.identity.login.invalid_request", "Invalid login request", http.StatusBadRequest)
var LoginFailed = coreerrors.NewDefinition("school.identity.login.failed", "Login failed", http.StatusUnauthorized)
