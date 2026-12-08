package impl_test

import (
	"encoding/json"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	"reflect"
	"strings"
	"testing"
	"time"

	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/mappers/account/impl"
)

func TestAccountResponseMapping(t *testing.T) {
	mapper := impl.New()
	now := time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC)
	private := "not-for-response"
	for _, tc := range []struct {
		raw  json.RawMessage
		want []string
	}{
		{nil, []string{}},
		{json.RawMessage("null"), []string{}},
		{json.RawMessage("[]"), []string{}},
		{json.RawMessage("{"), []string{}},
		{json.RawMessage(`["role-a","role-b"]`), []string{"role-a", "role-b"}},
	} {
		account := entity.Account{AccountID: "account", PersonGID: "person", Email: "account@example.com", Status: domainconstants.Active, Version: 3, CreatedAt: now, UpdatedAt: now, SecondaryRoleIDs: tc.raw, TenantID: &private, Phone: &private, RegistrationIdempotencyKey: &private, RegistrationRequestHash: &private, SearchDetails: private}
		out := mapper.ToResponse(account)
		if out.AccountID != account.AccountID || out.PersonGID != account.PersonGID || out.Email != account.Email || out.Status != string(account.Status) || out.Version != account.Version || !out.CreatedAt.Equal(now) || !out.UpdatedAt.Equal(now) || !reflect.DeepEqual(out.SecondaryRoleIDs, tc.want) {
			t.Fatalf("unexpected response for %s: %+v", tc.raw, out)
		}
		body, err := json.Marshal(out)
		if err != nil || strings.Contains(string(body), private) {
			t.Fatalf("private account data exposed: %s, %v", body, err)
		}
	}
}
