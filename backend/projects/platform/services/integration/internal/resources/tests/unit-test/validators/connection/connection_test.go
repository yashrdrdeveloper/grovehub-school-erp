package connection_test

import (
	"errors"
	"strings"
	"testing"

	coreannotation "grovehub/libs/core/annotation"
	providerdto "grovehub/services/integration/internal/app/adapters/dto"
	maildto "grovehub/services/integration/internal/app/adapters/mail/dto"
	errorcode "grovehub/services/integration/internal/app/constants/error"
	dto "grovehub/services/integration/internal/app/dto/connection"
	validator "grovehub/services/integration/internal/app/validators/connection"
	impl "grovehub/services/integration/internal/app/validators/connection/impl"
)

func TestRejectInvalidConnectionIdentifiers(t *testing.T) {
	v := impl.NewConnectionValidator()
	for _, value := range []string{"", "unknown", "00000000-0000-0000-0000-000000000000", "E93696CC-15F0-4E06-9577-0D5CFC2A83C8"} {
		_, err := coreannotation.Process(validator.PairInput{TenantID: value, ResourceID: "01a1b210-402c-7622-a33c-f82ceba26c7d"}, v.PairRules())
		if !errors.Is(err, errorcode.ErrInvalidConnection) {
			t.Fatalf("ID %q should be rejected: %v", value, err)
		}
	}
}

func TestCreateValidatesTenantAndOwnerWithoutProviderLookup(t *testing.T) {
	v := impl.NewConnectionValidator()
	tenant := "018f5d04-315c-75a9-b890-df0d02e787c1"
	owner := "01a1b210-402c-7622-a33c-f82ceba26c7d"
	if _, err := coreannotation.Process(validator.CreateInput{TenantID: tenant, Request: dto.CreateConnection{OwnerGID: owner, Provider: "GMAIL"}}, v.CreateRules()); err != nil {
		t.Fatal(err)
	}
	if _, err := coreannotation.Process(validator.CreateInput{TenantID: tenant, Request: dto.CreateConnection{OwnerGID: "bad", Provider: "GMAIL"}}, v.CreateRules()); !errors.Is(err, errorcode.ErrInvalidConnection) {
		t.Fatalf("expected invalid owner: %v", err)
	}
}

func TestSchoolRegistryCanonicalUUID(t *testing.T) {
	v := impl.NewConnectionValidator()
	school := "11111111-1111-4111-8111-111111111111"
	if _, err := coreannotation.Process(validator.PairInput{TenantID: school, ResourceID: "01a1b210-402c-7622-a33c-f82ceba26c7d"}, v.PairRules()); err != nil {
		t.Fatal(err)
	}
	if _, err := coreannotation.Process(validator.PairInput{TenantID: school, ResourceID: school}, v.PairRules()); !errors.Is(err, errorcode.ErrInvalidConnection) {
		t.Fatal("non-v7 resource accepted", err)
	}
}

func TestOperationRules(t *testing.T) {
	v := impl.NewConnectionValidator()
	tenant := "11111111-1111-4111-8111-111111111111"
	connectionID := "01a1b210-402c-7622-a33c-f82ceba26c7d"
	t.Run("test direction canonicalization and rejection", func(t *testing.T) {
		got, err := coreannotation.Process(validator.TestInput{TenantID: tenant, ResourceID: connectionID, Direction: " outbound "}, v.TestRules())
		if err != nil || got.Direction != "OUTBOUND" {
			t.Fatalf("unexpected test input: %#v, %v", got, err)
		}
		_, err = coreannotation.Process(validator.TestInput{TenantID: tenant, ResourceID: connectionID, Direction: "SIDEWAYS"}, v.TestRules())
		if !errors.Is(err, errorcode.ErrInvalidConnection) {
			t.Fatalf("invalid test direction accepted: %v", err)
		}
	})
	t.Run("OAuth finish validates before consuming state", func(t *testing.T) {
		input := validator.OAuthFinishInput{Provider: "GMAIL", Code: "code", State: "0123456789012345678901234567890123456789"}
		if _, err := coreannotation.Process(input, v.FinishOAuthRules()); err != nil {
			t.Fatal(err)
		}
		input.Code = ""
		if _, err := coreannotation.Process(input, v.FinishOAuthRules()); !errors.Is(err, errorcode.ErrOAuthInvalid) {
			t.Fatalf("empty OAuth code accepted: %v", err)
		}
	})
	t.Run("action canonicalization preserves the existing byte limit", func(t *testing.T) {
		got, err := coreannotation.Process(validator.ActionInput{TenantID: tenant, ResourceID: connectionID, Action: "  mail.send  "}, v.ActionRules())
		if err != nil || got.Action != "mail.send" {
			t.Fatalf("unexpected action: %#v, %v", got, err)
		}
		tooLong := validator.ActionInput{TenantID: tenant, ResourceID: connectionID, Action: providerdto.Action(strings.Repeat("a", 101))}
		if _, err := coreannotation.Process(tooLong, v.ActionRules()); !errors.Is(err, errorcode.ErrInvalidConnection) {
			t.Fatalf("overlong action accepted: %v", err)
		}
	})
	for name, rules := range map[string]coreannotation.ValidationRules[validator.PairInput]{
		"watch":       v.WatchRules(),
		"list tests":  v.ListTestsRules(),
		"begin OAuth": v.BeginOAuthRules(),
	} {
		t.Run(name+" uses typed ownership identifiers", func(t *testing.T) {
			if _, err := coreannotation.Process(validator.PairInput{TenantID: tenant, ResourceID: connectionID}, rules); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestMailSendValidationOwnsBusinessInputRules(t *testing.T) {
	v := impl.NewConnectionValidator()
	valid := maildto.Send{To: []string{"person@example.test"}, Subject: "Hello", Body: maildto.Body{Text: "message"}}
	if _, err := coreannotation.Process(valid, v.MailSendRules()); err != nil {
		t.Fatalf("valid mail input was rejected: %v", err)
	}
	invalid := valid
	invalid.To = []string{"person@example.test\r\nBcc:other@example.test"}
	if _, err := coreannotation.Process(invalid, v.MailSendRules()); !errors.Is(err, errorcode.ErrInvalidMail) {
		t.Fatalf("header injection was not rejected by the service validator: %v", err)
	}
}
