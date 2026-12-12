package impl_test

import (
	"context"
	"testing"

	dto "grovehub/services/registry/internal/app/dto/project"
	serviceimpl "grovehub/services/registry/internal/app/services/project/operations/create/impl"
)

func TestCreateRejectsMissingStrategy(t *testing.T) {
	operation := &serviceimpl.CreateOperation{}
	if _, err := operation.Create(context.Background(), dto.CreateInput{}); err == nil {
		t.Fatal("Create accepted a missing strategy")
	}
}
