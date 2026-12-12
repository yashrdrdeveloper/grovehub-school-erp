package impl_test

import (
	"context"
	"testing"

	corepipeline "grovehub/libs/core/pipeline"
	persondto "grovehub/services/foundation/internal/app/dto/person"
	deactivateflow "grovehub/services/foundation/internal/app/services/person/operations/deactivate/flows"
	serviceimpl "grovehub/services/foundation/internal/app/services/person/operations/deactivate/impl"
	strategyimpl "grovehub/services/foundation/internal/app/services/person/operations/deactivate/strategies/impl"
	validatorimpl "grovehub/services/foundation/internal/app/validators/person/impl"
	fixtures "grovehub/services/foundation/internal/resources/tests/helpers/person"
)

func TestDeactivateRejectsMissingOperationDependencies(t *testing.T) {
	var nilOperation *serviceimpl.DeactivateOperation
	if _, err := nilOperation.Deactivate(context.Background(), persondto.DeactivatePersonRequest{}); err == nil {
		t.Fatal("nil operation returned no error")
	}
	if _, err := serviceimpl.New(nil, nil).Deactivate(context.Background(), persondto.DeactivatePersonRequest{}); err == nil {
		t.Fatal("missing validator returned no error")
	}
	if _, err := serviceimpl.New(nil, validatorimpl.NewPersonValidator()).Deactivate(context.Background(), fixtures.DeactivateRequest()); err == nil {
		t.Fatal("missing strategy returned no error")
	}
}

func TestDeactivatePersistFailsClosedWhenPersistenceDependenciesAreMissing(t *testing.T) {
	strategy := strategyimpl.New(nil, nil, nil, nil, nil)
	flow := deactivateflow.Deactivate{}
	if _, _, err := corepipeline.RunService(context.Background(), &flow, strategy.Persist); err == nil {
		t.Fatal("Deactivate persist dereferenced missing persistence dependencies")
	}
}
