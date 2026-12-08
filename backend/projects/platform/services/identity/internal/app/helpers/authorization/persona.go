package authorization

import (
	"regexp"

	authconstants "grovehub/services/identity/internal/app/constants/authorization"
)

var pattern = regexp.MustCompile(authconstants.PersonaCodePattern)

// IsKnownPersona validates the portable code format. The consuming project owns the vocabulary.
func IsKnownPersona(code authconstants.PersonaCode) bool {
	return pattern.MatchString(string(code))
}
