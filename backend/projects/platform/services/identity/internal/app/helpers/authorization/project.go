package authorization

import (
	"regexp"
	"strings"

	"github.com/google/uuid"
)

var projectCodePattern = regexp.MustCompile(`^PROJECT_([0-9A-F]{32})_[A-Z][A-Z0-9_]{0,63}$`)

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
