package impl_test

import (
	"context"
	"testing"

	"grovehub/libs/platform/scope"
	dto "grovehub/services/audit/internal/app/dto/receipt"
	serviceimpl "grovehub/services/audit/internal/app/services/receipt/operations/write/impl"
)

func TestWriteRejectsMissingStrategy(t *testing.T) {
	operation := &serviceimpl.WriteOperation{}
	if err := operation.Write(context.Background(), scope.Target{}, dto.Input{}); err == nil {
		t.Fatal("Write accepted a missing strategy")
	}
}
