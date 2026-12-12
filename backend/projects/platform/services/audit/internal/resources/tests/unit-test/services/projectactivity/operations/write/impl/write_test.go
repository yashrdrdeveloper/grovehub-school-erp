package impl_test

import (
	"context"
	"testing"

	dto "grovehub/services/audit/internal/app/dto/projectactivity"
	serviceimpl "grovehub/services/audit/internal/app/services/projectactivity/operations/write/impl"
)

func TestWriteRejectsMissingStrategy(t *testing.T) {
	operation := &serviceimpl.WriteOperation{}
	if err := operation.Write(context.Background(), "project", dto.Input{}); err == nil {
		t.Fatal("Write accepted a missing strategy")
	}
}
