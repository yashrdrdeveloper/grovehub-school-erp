package authorization

import (
	"regexp"

	authconstants "grovehub/services/identity/internal/app/constants/authorization"
)

var pattern = regexp.MustCompile(`^[A-Z][A-Z0-9_]{0,63}$`)

// IsKnownPersona validates the portable code format. The consuming project owns the vocabulary.
func IsKnownPersona(code authconstants.PersonaCode) bool {
	return pattern.MatchString(string(code))
}
