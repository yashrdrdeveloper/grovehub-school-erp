package impl_test

import (
	"context"
	"errors"
	"testing"

	accessor "grovehub/services/identity/internal/app/accessor/integration"
	accessorimpl "grovehub/services/identity/internal/app/accessor/integration/impl"
	connection "grovehub/services/integration/client/connection"
)

type connectionClient struct {
	connection.Client
	ctx      context.Context
	tenantID string
	request  connection.SystemMailRequest
	err      error
}

func (client *connectionClient) SendSystemMail(ctx context.Context, tenantID string, request connection.SystemMailRequest) (connection.SystemMailReceipt, error) {
	client.ctx = ctx
	client.tenantID = tenantID
	client.request = request
	return connection.SystemMailReceipt{Accepted: true}, client.err
}

func TestIntegrationAccessorForwardsSystemMail(t *testing.T) {
	ctx := context.WithValue(context.Background(), struct{}{}, "caller-context")
	failure := errors.New("transport failed")
	client := &connectionClient{err: failure}
	boundary := accessorimpl.New(client)
	request := accessor.SystemMailRequest{DeliveryID: "delivery", Subject: "welcome"}
	receipt, err := boundary.SendSystemMail(ctx, "tenant", request)
	if err != failure || !receipt.Accepted {
		t.Fatalf("SendSystemMail() = (%+v, %v), want accepted receipt and original error", receipt, err)
	}
	if client.ctx != ctx || client.tenantID != "tenant" || client.request.DeliveryID != request.DeliveryID {
		t.Fatalf("provider call = (ctx=%v, tenant=%q, request=%+v), caller values were not forwarded", client.ctx, client.tenantID, client.request)
	}
}

func TestIntegrationAccessorRejectsNilClient(t *testing.T) {
	if accessorimpl.New(nil) != nil {
		t.Fatal("New(nil) returned an Accessor")
	}
}
