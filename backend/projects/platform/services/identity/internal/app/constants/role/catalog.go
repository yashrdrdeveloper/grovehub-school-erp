package role

import "grovehub/services/identity/internal/app/constants/persona"

// IsAssignable checks the syntax of a historical role code only.
// Authorization must use persisted tenant role assignments.
func IsAssignable(id string) bool {
	return persona.Known(persona.Code(id))
}
