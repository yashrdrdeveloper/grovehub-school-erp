package helpers

import (
	"strings"

	coreerrors "grovehub/libs/core/errors"
	definitions "grovehub/services/identity/internal/app/constants/error"
)

// mapUntypedError preserves existing response semantics until all producers
// expose typed failures. Typed mappings always take precedence.
func mapUntypedError(err error) error {
	message := err.Error()
	switch {
	case strings.Contains(message, "invalid credentials"), strings.Contains(message, "invalid refresh token"):
		return coreerrors.NewError(definitions.InvalidCredentials)
	case strings.Contains(message, "invalid proof"), strings.Contains(message, "invalid reset grant"), strings.Contains(message, "invalid or expired"):
		return coreerrors.NewError(definitions.InvalidToken)
	case strings.Contains(message, "authentication required"):
		return coreerrors.NewError(definitions.Unauthorized)
	case strings.Contains(message, "forbidden"), strings.Contains(message, "unauthorized tenant"), strings.Contains(message, "recent authentication"):
		return coreerrors.NewError(definitions.Forbidden)
	case strings.Contains(message, "already"), strings.Contains(message, "version conflict"), strings.Contains(message, "status transition"):
		return coreerrors.NewError(definitions.Conflict)
	case strings.Contains(message, "username"):
		return coreerrors.NewErrorWithMetadata(definitions.InvalidRequest, map[string]any{"field": "username"})
	case strings.Contains(message, "invalid"), strings.Contains(message, "must be"), strings.Contains(message, "required"):
		return coreerrors.NewError(definitions.InvalidRequest)
	default:
		return coreerrors.NewError(definitions.Internal)
	}
}
