package connection_test

import (
	"errors"
	"testing"

	coreannotation "grovehub/libs/core/annotation"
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
