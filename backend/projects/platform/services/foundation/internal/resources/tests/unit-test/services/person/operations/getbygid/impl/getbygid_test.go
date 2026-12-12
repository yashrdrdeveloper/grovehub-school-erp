package impl_test

import (
	"context"
	"testing"

	persondto "grovehub/services/foundation/internal/app/dto/person"
	serviceimpl "grovehub/services/foundation/internal/app/services/person/operations/getbygid/impl"
	validatorimpl "grovehub/services/foundation/internal/app/validators/person/impl"
	fixtures "grovehub/services/foundation/internal/resources/tests/helpers/person"
)

func TestGetByGIDRejectsMissingOperationDependencies(t *testing.T) {
	var nilOperation *serviceimpl.GetByGIDOperation
	if _, err := nilOperation.GetByGID(context.Background(), persondto.GetPersonByGIDRequest{}); err == nil {
		t.Fatal("nil operation returned no error")
	}
	if _, err := serviceimpl.New(nil, nil).GetByGID(context.Background(), persondto.GetPersonByGIDRequest{}); err == nil {
		t.Fatal("missing validator returned no error")
	}
	if _, err := serviceimpl.New(nil, validatorimpl.NewPersonValidator()).GetByGID(context.Background(), fixtures.GetRequest()); err == nil {
		t.Fatal("missing strategy returned no error")
	}
}
