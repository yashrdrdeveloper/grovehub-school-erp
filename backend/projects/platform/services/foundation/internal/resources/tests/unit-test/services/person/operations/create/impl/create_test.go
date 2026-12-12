package impl_test

import (
	"context"
	"testing"

	dto "grovehub/services/foundation/internal/app/dto/person"
	serviceimpl "grovehub/services/foundation/internal/app/services/person/operations/create/impl"
	strategyimpl "grovehub/services/foundation/internal/app/services/person/operations/create/strategies/impl"
)

func TestCreateRejectsMissingStrategy(t *testing.T) {
	operation := &serviceimpl.CreateOperation{}
	if _, _, err := operation.Create(context.Background(), dto.CreatePersonRequest{}); err == nil {
		t.Fatal("Create accepted a missing strategy")
	}
}

func TestCreateFailsClosedWhenContactRepositoryIsMissing(t *testing.T) {
	strategy := strategyimpl.NewCreateStrategy(nil, nil, nil, nil, nil)
	operation := serviceimpl.New(strategy)
	request := dto.CreatePersonRequest{RequestBody: dto.CreatePerson{
		Contacts: dto.Contacts{Emails: []dto.ContactValue{{Value: "person@example.com", IsPrimary: true}}},
	}}
	if _, _, err := operation.Create(context.Background(), request); err == nil {
		t.Fatal("Create dereferenced a missing contact repository")
	}
}
