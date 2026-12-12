package impl_test

import (
	"context"
	"testing"

	dto "grovehub/services/integration/internal/app/dto/connection"
	serviceimpl "grovehub/services/integration/internal/app/services/connection/operations/sendmail/impl"
)

func TestSendSystemMailRejectsMissingExecutor(t *testing.T) {
	operation := &serviceimpl.SendMailOperation{}
	_, err := operation.SendSystemMail(context.Background(), "tenant", dto.SystemMailRequest{
		Recipients: []string{"recipient@example.test"},
		Subject:    "subject",
		TextBody:   "body",
	})
	if err == nil {
		t.Fatal("SendSystemMail accepted a missing executor")
	}
}
