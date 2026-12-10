package impl_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"grovehub/services/integration/client/mail"
	"grovehub/services/integration/internal/app/repository/maildelivery"
	"grovehub/services/integration/internal/app/services/mail/operations/reconciliation/impl"
	mailreconciliation "grovehub/services/integration/internal/app/validators/mailreconciliation/impl"
)

type receipts struct {
	rows []maildelivery.Receipt
	err  error
}

func (r receipts) ListReceiptPage(_ context.Context, tenant, after string, limit int) ([]maildelivery.Receipt, error) {
	if tenant != "tenant" {
		return nil, errors.New("incorrect tenant")
	}
	if r.err != nil {
		return nil, r.err
	}
	var out []maildelivery.Receipt
	for _, row := range r.rows {
		if row.DeliveryID > after && len(out) < limit {
			out = append(out, row)
		}
	}
	return out, nil
}

func id(n int) string { return fmt.Sprintf("00000000-0000-0000-0000-%012d", n) }

func TestReceiptPages(t *testing.T) {
	now := time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC)
	var source receipts
	for n := 1; n <= 260; n++ {
		source.rows = append(source.rows, maildelivery.Receipt{DeliveryID: id(n), State: "ACCEPTED", AcceptedAt: &now})
	}
	snapshot := func(ctx context.Context, read func(context.Context, time.Time) error) error { return read(ctx, now) }
	op := impl.New(source, snapshot, mailreconciliation.NewMailReconciliationValidator())
	first, err := op.Search(context.Background(), mail.SearchRequest{TenantID: "tenant", Limit: 2})
	if err != nil || len(first.Receipts) != 2 || first.NextCursor != id(2) {
		t.Fatalf("first page: %+v %v", first, err)
	}
	if first.Receipts[0].State != "ACCEPTED" {
		t.Fatal(first)
	}
	second, err := op.Search(context.Background(), mail.SearchRequest{TenantID: "tenant", After: first.NextCursor, Limit: 2})
	if err != nil || len(second.Receipts) != 2 || second.Receipts[0].DeliveryID != id(3) || second.NextCursor != id(4) {
		t.Fatal(second, err)
	}
	for _, input := range []mail.SearchRequest{{TenantID: "", Limit: 1}, {TenantID: "tenant", Limit: 0}, {TenantID: "tenant", Limit: 501}, {TenantID: "tenant", Limit: 1, After: "invalid"}} {
		if _, err := op.Search(context.Background(), input); !errors.Is(err, mail.ErrInvalidScope) {
			t.Fatal(input, err)
		}
	}
	failed := impl.New(receipts{err: errors.New("unavailable")}, snapshot, mailreconciliation.NewMailReconciliationValidator())
	if report, err := failed.Search(context.Background(), mail.SearchRequest{TenantID: "tenant", Limit: 1}); err == nil || report.TenantID != "" {
		t.Fatal(report, err)
	}
}
