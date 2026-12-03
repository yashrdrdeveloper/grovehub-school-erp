package impl

import "grovehub/services/identity/internal/app/services/authentication"

// delegate promotes unmodified operations without exposing a public field
// that callers can use to bypass the guard's admission checks.
type delegate interface {
	authentication.Service
}
