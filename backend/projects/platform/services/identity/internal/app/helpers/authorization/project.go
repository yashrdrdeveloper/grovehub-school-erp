package authorization

import (
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	"regexp"
	"strings"

	"github.com/google/uuid"
)

var projectCodePattern = regexp.MustCompile(authconstants.ProjectCodePattern)

// ProjectCodeOwner extracts the namespace only. It never proves authorization.
func ProjectCodeOwner(code string) string {
	match := projectCodePattern.FindStringSubmatch(code)
	if len(match) != 2 {
		return ""
	}
	id, err := uuid.Parse(strings.ToLower(match[1]))
	if err != nil || id == uuid.Nil {
		return ""
	}
	return id.String()
}
