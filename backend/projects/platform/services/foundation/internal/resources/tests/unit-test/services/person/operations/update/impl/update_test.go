package impl_test

import (
	"context"
	"testing"

	corepipeline "grovehub/libs/core/pipeline"
	dto "grovehub/services/foundation/internal/app/dto/person"
	updateflow "grovehub/services/foundation/internal/app/services/person/operations/update/flows"
	serviceimpl "grovehub/services/foundation/internal/app/services/person/operations/update/impl"
	strategyimpl "grovehub/services/foundation/internal/app/services/person/operations/update/strategies/impl"
)

func TestUpdateRejectsMissingStrategy(t *testing.T) {
	operation := &serviceimpl.UpdateOperation{}
	if _, err := operation.Update(context.Background(), dto.UpdatePersonRequest{}); err == nil {
		t.Fatal("Update accepted a missing strategy")
	}
}

func TestUpdatePersistFailsClosedWhenPersistenceDependenciesAreMissing(t *testing.T) {
	strategy := strategyimpl.New(nil, nil, nil, nil, nil)
	flow := updateflow.Update{}
	if _, _, err := corepipeline.RunService(context.Background(), &flow, strategy.Persist); err == nil {
		t.Fatal("Update persist dereferenced missing persistence dependencies")
	}
}
