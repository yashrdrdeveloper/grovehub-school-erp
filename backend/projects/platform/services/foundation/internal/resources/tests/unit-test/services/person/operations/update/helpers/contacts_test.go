package helpers_test

import (
	domainconstants "grovehub/services/foundation/internal/app/constants/domain"
	"testing"

	"grovehub/services/foundation/internal/app/entity"
	"grovehub/services/foundation/internal/app/services/person/operations/update/helpers"
)

func TestContactsEqualUsesIdentityAndUserFacingFields(t *testing.T) {
	original := []entity.Contact{{Type: domainconstants.ContactTypeEmail, NormalizedValue: "p@example.com", Value: "p@example.com", IsPrimary: true, IsVerified: true}}
	duplicate := []entity.Contact{{Type: domainconstants.ContactTypeEmail, NormalizedValue: "p@example.com", Value: "p@example.com", IsPrimary: true, IsVerified: true}}
	if !helpers.ContactsEqual(original, duplicate) {
		t.Fatal("equivalent contacts should compare equal")
	}
	if !helpers.ContactsEqual(nil, nil) {
		t.Fatal("empty contact slices must compare equal")
	}
	duplicate[0].IsVerified = false
	if helpers.ContactsEqual(original, duplicate) {
		t.Fatal("verification changes must not be ignored")
	}
	duplicate[0].IsVerified = true
	duplicate[0].Type = domainconstants.ContactTypePhone
	if helpers.ContactsEqual(original, duplicate) {
		t.Fatal("different contact types must not match")
	}
}
