package impl_test

import (
	"context"
	"testing"

	dto "grovehub/services/registry/internal/app/dto/project"
	serviceimpl "grovehub/services/registry/internal/app/services/project/operations/changestatus/impl"
)

func TestChangeStatusRejectsMissingStrategy(t *testing.T) {
	operation := &serviceimpl.ChangeStatusOperation{}
	if _, err := operation.ChangeStatus(context.Background(), "project", dto.StatusInput{}); err == nil {
		t.Fatal("ChangeStatus accepted a missing strategy")
	}
}
