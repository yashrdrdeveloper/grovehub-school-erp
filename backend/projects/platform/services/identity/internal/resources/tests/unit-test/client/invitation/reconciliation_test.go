package invitation_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"grovehub/services/identity/client/invitation"
	"grovehub/services/integration/client/mail"
)

type sourceReader struct {
	rows   []invitation.Delivery
	err    error
	ctx    context.Context
	tenant string
	after  string
	limit  int
}

func (r *sourceReader) ListDeliveryPage(ctx context.Context, tenantID, after string, limit int) ([]invitation.Delivery, error) {
	r.ctx, r.tenant, r.after, r.limit = ctx, tenantID, after, limit
	return r.rows, r.err
}

func TestMailJobReaderAdapter(t *testing.T) {
	now := time.Now()
	reason := "DELIVERY_UNCERTAIN"
	row := invitation.Delivery{
		DeliveryID: "delivery", AccountID: "account", Purpose: "setup",
		SentAt: &now, SuppressedAt: &now, SuppressionReason: &reason, LeaseUntil: &now,
	}
	source := &sourceReader{rows: []invitation.Delivery{row}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	reader := invitation.AsMailJobReader(source)
	rows, err := reader.ListDeliveryPage(ctx, "tenant", "cursor", 42)
	if err != nil || !reflect.DeepEqual(rows, []mail.Delivery{mail.Delivery(row)}) {
		t.Fatalf("unexpected projection: %+v, %v", rows, err)
	}
	if source.ctx != ctx || source.tenant != "tenant" || source.after != "cursor" || source.limit != 42 {
		t.Fatal("request scope or snapshot context changed")
	}
	source.err = errors.New("read failed")
	if rows, err := reader.ListDeliveryPage(ctx, "tenant", "cursor", 42); rows != nil || !errors.Is(err, source.err) {
		t.Fatalf("unexpected error: %v", err)
	}
	source.err, source.rows = nil, nil
	if rows, err := reader.ListDeliveryPage(ctx, "tenant", "cursor", 42); rows != nil || err != nil {
		t.Fatalf("unexpected empty page: %v, %v", rows, err)
	}
	if invitation.AsMailJobReader(nil) != nil {
		t.Fatal("nil reader was not preserved")
	}
}
