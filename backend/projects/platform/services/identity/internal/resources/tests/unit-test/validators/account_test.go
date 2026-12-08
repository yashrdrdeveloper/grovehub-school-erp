package validator_test

import (
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	"reflect"
	"strings"
	"testing"

	coreannotation "grovehub/libs/core/annotation"
	coresearch "grovehub/libs/core/search"
	searchfield "grovehub/services/identity/internal/app/constants/search"
	accountdto "grovehub/services/identity/internal/app/dto/account"
	searchconfig "grovehub/services/identity/internal/app/repository/account/helpers/search"
	validator "grovehub/services/identity/internal/app/validators/account/impl"
)

func TestAccountUsernamePolicy(t *testing.T) {
	rules := validator.New()
	username := " John.Doe "
	request, err := coreannotation.Process(accountdto.Update{Username: &username, Version: version(2)}, rules.UpdateRules())
	if err != nil || *request.Username != "john.doe" {
		t.Fatal("username normalization failed", err)
	}
	username = "bad username"
	if _, err := coreannotation.Process(accountdto.Update{Username: &username, Version: version(2)}, rules.UpdateRules()); err == nil {
		t.Fatal("space should be rejected")
	}
}

func version(value int64) *int64 { return &value }

func TestAccountSearchRejectsUntrustedFields(t *testing.T) {
	rules := validator.New()
	_, err := rules.Search(coresearch.Request{
		Filters: []coresearch.Filter{{
			Field:    "passwordHash",
			Operator: coresearch.OperatorEquals,
			Values:   []string{"bad"},
		}},
	})
	if err == nil {
		t.Fatal("passwordHash filter accepted")
	}
	_, err = rules.Search(coresearch.Request{
		Filters: []coresearch.Filter{{
			Field:    "status",
			Operator: coresearch.OperatorEquals,
			Values:   []string{"ACTIVE OR 1=1"},
		}},
	})
	if err == nil {
		t.Fatal("untrusted status accepted")
	}
}

func TestAccountSearchAcceptsEntityStatuses(t *testing.T) {
	rules := validator.New()
	for _, status := range []domainconstants.AccountStatus{domainconstants.Active, domainconstants.PendingSetup, domainconstants.Suspended, domainconstants.Deactivated} {
		_, err := rules.Search(coresearch.Request{
			Filters: []coresearch.Filter{{
				Field:    searchfield.Status,
				Operator: coresearch.OperatorEquals,
				Values:   []string{string(status)},
			}},
		})
		if err != nil {
			t.Errorf("entity status %s rejected: %v", status, err)
		}
	}
}

func TestAccountSearchFieldsMatchDTOAndSQL(t *testing.T) {
	fields := map[string]string{
		searchfield.AccountID: "AccountID",
		searchfield.PersonGID: "PersonGID",
		searchfield.Username:  "Username",
		searchfield.Email:     "Email",
		searchfield.Status:    "Status",
		searchfield.CreatedAt: "CreatedAt",
		searchfield.UpdatedAt: "UpdatedAt",
	}
	typeOfAccount := reflect.TypeOf(accountdto.Account{})
	for fieldName, goName := range fields {
		field, ok := typeOfAccount.FieldByName(goName)
		if !ok || strings.Split(field.Tag.Get("json"), ",")[0] != fieldName {
			t.Errorf("search field %q does not match response JSON for %s", fieldName, goName)
		}
		if _, ok := searchconfig.AccountConfig.ScalarFields[fieldName]; !ok {
			t.Errorf("search field %q missing from repository SQL allowlist", fieldName)
		}
	}
	for _, fieldName := range []string{searchfield.AccountID, searchfield.Username, searchfield.Status, searchfield.CreatedAt, searchfield.UpdatedAt} {
		if _, ok := searchconfig.AccountConfig.SortFields[fieldName]; !ok {
			t.Errorf("sort field %q missing from repository SQL allowlist", fieldName)
		}
	}
}
