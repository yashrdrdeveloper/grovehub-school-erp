package impl_test

import (
	"context"
	"testing"

	dto "grovehub/services/registry/internal/app/dto/capability"
	serviceimpl "grovehub/services/registry/internal/app/services/capability/operations/register/impl"
)

func TestRegisterRejectsMissingStrategy(t *testing.T) {
	if _, err := (&serviceimpl.RegisterOperation{}).Register(context.Background(), dto.RegisterInput{}); err == nil {
		t.Fatal("Register accepted a missing strategy")
	}
}
