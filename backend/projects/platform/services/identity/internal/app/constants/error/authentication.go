package errorcode

import (
	"net/http"

	coreerrors "grovehub/libs/core/errors"
)

var (
	InvalidCredentials    = coreerrors.NewDefinition("IDENTITY_INVALID_CREDENTIALS", "Invalid credentials", http.StatusUnauthorized)
	Unauthorized          = coreerrors.NewDefinition("IDENTITY_UNAUTHORIZED", "Authentication required", http.StatusUnauthorized)
	InvalidToken          = coreerrors.NewDefinition("IDENTITY_TOKEN_INVALID", "Token is invalid or expired", http.StatusUnauthorized)
	ResetAttemptsExceeded = coreerrors.NewDefinition("IDENTITY_RESET_ATTEMPTS_EXCEEDED", "Password reset attempts exhausted. Request a new reset link.", http.StatusTooManyRequests)
	SetupAttemptsExceeded = coreerrors.NewDefinition("IDENTITY_SETUP_ATTEMPTS_EXCEEDED", "Account activation attempts exhausted", http.StatusTooManyRequests)
)
