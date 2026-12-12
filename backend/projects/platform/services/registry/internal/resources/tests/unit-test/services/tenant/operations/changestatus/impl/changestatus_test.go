package impl_test

import (
	"context"
	"testing"

	dto "grovehub/services/registry/internal/app/dto/tenant"
	serviceimpl "grovehub/services/registry/internal/app/services/tenant/operations/changestatus/impl"
)

func TestChangeStatusRejectsMissingStrategy(t *testing.T) {
	operation := &serviceimpl.ChangeStatusOperation{}
	if _, err := operation.ChangeStatus(context.Background(), "project", "tenant", dto.StatusInput{}); err == nil {
		t.Fatal("ChangeStatus accepted a missing strategy")
	}
}
