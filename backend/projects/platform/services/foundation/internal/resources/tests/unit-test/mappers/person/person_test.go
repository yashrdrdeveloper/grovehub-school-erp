package person_test

import (
	"encoding/json"
	"testing"
	"time"

	domain "grovehub/services/foundation/internal/app/constants/domain"
	"grovehub/services/foundation/internal/app/entity"
	mapperimpl "grovehub/services/foundation/internal/app/mappers/person/impl"
)

func TestPersonResponseProjectionPreservesContactGroupingAndNullSemantics(t *testing.T) {
	created := time.Date(2026, 5, 6, 7, 8, 9, 123456789, time.UTC)
	mapper := mapperimpl.NewPersonMapper()
	value := entity.Person{
		GID: "person-1", FirstName: "Ada", MiddleName: nil, LastName: "Lovelace",
		Status: domain.PersonStatusActive, Version: 5, CreatedAt: created, UpdatedAt: created.Add(time.Second),
	}
	contacts := []entity.Contact{
		{Type: domain.ContactTypePhone, Value: "+1-555-0100", IsPrimary: true, IsVerified: true},
		{Type: domain.ContactTypeEmail, Value: "ada@example.test", IsVerified: true},
		{Type: domain.ContactType("UNSUPPORTED"), Value: "hidden"},
		{Type: domain.ContactTypeEmail, Value: "work@example.test", IsPrimary: true},
	}
	got := mapper.ToPersonResponse(value, contacts)
	if got.MiddleName != "" || got.Status != string(domain.PersonStatusActive) || len(got.Contacts.Emails) != 2 || len(got.Contacts.Phones) != 1 {
		t.Fatalf("person projection mismatch: %#v", got)
	}
	if got.Contacts.Emails[0].Value != "ada@example.test" || got.Contacts.Emails[1].Value != "work@example.test" || got.Contacts.Phones[0].Value != "+1-555-0100" {
		t.Fatalf("contact order or grouping changed: %#v", got.Contacts)
	}
	if !got.Contacts.Phones[0].IsPrimary || !got.Contacts.Phones[0].IsVerified || !got.Contacts.Emails[0].IsVerified || !got.Contacts.Emails[1].IsPrimary {
		t.Fatalf("contact flags changed: %#v", got.Contacts)
	}
	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"gid":"person-1","firstName":"Ada","lastName":"Lovelace","contacts":{"emails":[{"value":"ada@example.test","isPrimary":false,"isVerified":true},{"value":"work@example.test","isPrimary":true,"isVerified":false}],"phones":[{"value":"+1-555-0100","isPrimary":true,"isVerified":true}]},"status":"ACTIVE","version":5,"createdAt":"2026-05-06T07:08:09.123456789Z","updatedAt":"2026-05-06T07:08:10.123456789Z"}`
	if string(encoded) != want {
		t.Fatalf("response JSON mismatch:\n got: %s\nwant: %s", encoded, want)
	}
}

func TestPersonResponseProjectionUsesNonNilEmptyContactLists(t *testing.T) {
	mapper := mapperimpl.NewPersonMapper()
	got := mapper.ToPersonResponse(entity.Person{MiddleName: stringPointer("")}, nil)
	if got.MiddleName != "" || got.Contacts.Emails == nil || got.Contacts.Phones == nil || len(got.Contacts.Emails) != 0 || len(got.Contacts.Phones) != 0 {
		t.Fatalf("empty response semantics changed: %#v", got)
	}
}

func stringPointer(value string) *string { return &value }
