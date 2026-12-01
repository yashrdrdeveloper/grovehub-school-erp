package query

import (
	"strings"

	"grovehub/services/foundation/internal/app/entity"
	queryconstants "grovehub/services/foundation/internal/app/repository/contact/constants/query"
)

// ContactIdentityPredicate builds a bound predicate for the supplied contact identities.
// Callers handle empty collections before applying the predicate.
func ContactIdentityPredicate(contacts []entity.Contact) (string, []any) {
	conditions := make([]string, 0, len(contacts))
	args := make([]any, 0, len(contacts)*2)
	for _, contact := range contacts {
		conditions = append(conditions, queryconstants.ByContactIdentity)
		args = append(args, contact.Type, contact.NormalizedValue)
	}
	return strings.Join(conditions, " OR "), args
}
