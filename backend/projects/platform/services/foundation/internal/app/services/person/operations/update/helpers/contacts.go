package helpers

import (
	"grovehub/libs/core/utils"
	"grovehub/services/foundation/internal/app/entity"
)

// ContactsEqual compares PATCH contact values without considering audit timestamps.
func ContactsEqual(left, right []entity.Contact) bool {
	if utils.IsNotEqual(len(left), len(right)) {
		return false
	}
	rightByKey := make(map[entity.ContactIdentity]entity.Contact, len(right))
	for _, contact := range right {
		rightByKey[contact.Identity()] = contact
	}
	for _, contact := range left {
		other, exists := rightByKey[contact.Identity()]
		if !exists ||
			utils.IsNotEqual(other.Value, contact.Value) ||
			utils.IsNotEqual(other.IsPrimary, contact.IsPrimary) ||
			utils.IsNotEqual(other.IsVerified, contact.IsVerified) {
			return false
		}
	}
	return true
}
