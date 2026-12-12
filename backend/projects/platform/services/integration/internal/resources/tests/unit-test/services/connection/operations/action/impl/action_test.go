package impl_test

import (
	"context"
	"testing"

	providerdto "grovehub/services/integration/internal/app/providers/dto"
	serviceimpl "grovehub/services/integration/internal/app/services/connection/operations/action/impl"
)

func TestActionRejectsMissingStrategy(t *testing.T) {
	operation := &serviceimpl.ActionOperation{}
	if _, err := operation.ExecuteAction(context.Background(), "tenant", "connection", providerdto.Action("send"), nil); err == nil {
		t.Fatal("ExecuteAction accepted a missing strategy")
	}
	if _, err := operation.ExecuteSystemMail(context.Background(), "tenant", nil); err == nil {
		t.Fatal("ExecuteSystemMail accepted a missing strategy")
	}
	if err := operation.ConfigureSystemMailSender(context.Background(), "tenant", "connection"); err == nil {
		t.Fatal("ConfigureSystemMailSender accepted a missing strategy")
	}
}
