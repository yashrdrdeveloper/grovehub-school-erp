package impl_test

import (
	"context"
	"testing"

	dto "grovehub/services/registry/internal/app/dto/workload"
	serviceimpl "grovehub/services/registry/internal/app/services/workload/operations/registerkey/impl"
)

func TestRegisterKeyRejectsMissingStrategy(t *testing.T) {
	operation := &serviceimpl.RegisterKeyOperation{}
	if err := operation.RegisterKey(context.Background(), "workload", dto.KeyInput{}); err == nil {
		t.Fatal("RegisterKey accepted a missing strategy")
	}
}
