package impl_test

import (
	"context"
	"testing"

	dto "grovehub/services/integration/internal/app/dto/connection"
	serviceimpl "grovehub/services/integration/internal/app/services/connection/operations/create/impl"
)

func TestCreateRejectsMissingStrategy(t *testing.T) {
	operation := &serviceimpl.CreateOperation{}
	if _, err := operation.Create(context.Background(), "tenant", dto.CreateConnection{}); err == nil {
		t.Fatal("Create accepted a missing strategy")
	}
}
