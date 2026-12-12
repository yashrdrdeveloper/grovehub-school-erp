package impl_test

import (
	"context"
	"testing"

	dto "grovehub/services/registry/internal/app/dto/workload"
	serviceimpl "grovehub/services/registry/internal/app/services/workload/operations/creategrant/impl"
)

func TestCreateGrantRejectsMissingStrategy(t *testing.T) {
	operation := &serviceimpl.CreateGrantOperation{}
	if _, err := operation.CreateGrant(context.Background(), "workload", dto.GrantInput{}); err == nil {
		t.Fatal("CreateGrant accepted a missing strategy")
	}
}
