package authorization

import authconstants "grovehub/services/identity/internal/app/constants/authorization"

// IsAssignable checks the syntax of a historical role code only.
// Authorization must use persisted tenant role assignments.
func IsAssignable(id string) bool {
	return IsKnownPersona(authconstants.PersonaCode(id))
}
