package helpers

import (
	"strings"
	"time"

	searchfield "grovehub/services/foundation/internal/app/constants/search"
	"grovehub/services/foundation/internal/app/entity"
)

type cursorValueExtractor func(entity.Person) string

var personCursorExtractors = map[string]cursorValueExtractor{
	searchfield.GID:       func(person entity.Person) string { return person.GID },
	searchfield.FirstName: func(person entity.Person) string { return strings.ToLower(person.FirstName) },
	searchfield.LastName:  func(person entity.Person) string { return strings.ToLower(person.LastName) },
	searchfield.CreatedAt: func(person entity.Person) string { return person.CreatedAt.UTC().Format(time.RFC3339Nano) },
	searchfield.UpdatedAt: func(person entity.Person) string { return person.UpdatedAt.UTC().Format(time.RFC3339Nano) },
}

// PersonCursorValue returns the normalized value for an approved cursor field.
func PersonCursorValue(person entity.Person, field string) string {
	extract, ok := personCursorExtractors[field]
	if !ok {
		return ""
	}
	return extract(person)
}
