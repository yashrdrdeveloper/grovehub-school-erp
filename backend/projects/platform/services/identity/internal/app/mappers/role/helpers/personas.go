package helpers

import "grovehub/services/identity/internal/app/constants/persona"

// CopyPersonas preserves a non-nil empty response and isolates the source slice.
func CopyPersonas(values []persona.Code) []persona.Code {
	return append([]persona.Code{}, values...)
}
