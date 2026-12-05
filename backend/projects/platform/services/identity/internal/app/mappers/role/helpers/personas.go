package helpers

import authconstants "grovehub/services/identity/internal/app/constants/authorization"

// CopyPersonas preserves a non-nil empty response and isolates the source slice.
func CopyPersonas(values []authconstants.PersonaCode) []authconstants.PersonaCode {
	return append([]authconstants.PersonaCode{}, values...)
}
