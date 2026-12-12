package impl_test

import (
	"context"
	"testing"

	dto "grovehub/services/registry/internal/app/dto/workload"
	serviceimpl "grovehub/services/registry/internal/app/services/workload/operations/changestatus/impl"
)

func TestChangeStatusRejectsMissingStrategy(t *testing.T) {
	operation := &serviceimpl.ChangeStatusOperation{}
	if _, err := operation.ChangeStatus(context.Background(), "workload", dto.StatusInput{}); err == nil {
		t.Fatal("ChangeStatus accepted a missing strategy")
	}
}
