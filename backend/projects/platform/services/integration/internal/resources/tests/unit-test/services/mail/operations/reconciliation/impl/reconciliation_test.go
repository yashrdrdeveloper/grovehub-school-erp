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

type snapshotRunner func(context.Context, func(context.Context, time.Time) error) error

func (run snapshotRunner) Run(ctx context.Context, read func(context.Context, time.Time) error) error {
	return run(ctx, read)
}

func TestReceiptPages(t *testing.T) {
	now := time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC)
	var source receipts
	for n := 1; n <= 260; n++ {
		source.rows = append(source.rows, maildelivery.Receipt{DeliveryID: id(n), State: "ACCEPTED", AcceptedAt: &now})
	}
	snapshot := snapshotRunner(func(ctx context.Context, read func(context.Context, time.Time) error) error { return read(ctx, now) })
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
	request := mail.SearchRequest{TenantID: "tenant", Limit: 1}
	for _, operation := range []mail.Client{
		impl.New(source, snapshot, nil),
		impl.New(nil, snapshot, mailreconciliation.NewMailReconciliationValidator()),
		impl.New(source, nil, mailreconciliation.NewMailReconciliationValidator()),
	} {
		if report, err := operation.Search(context.Background(), request); err == nil || report.TenantID != "" {
			t.Fatalf("Search accepted a missing dependency: %+v %v", report, err)
		}
	}
}

func TestSearchRejectsInvalidContextBeforeOpeningSnapshot(t *testing.T) {
	request := mail.SearchRequest{TenantID: "tenant", Limit: 1}
	validator := mailreconciliation.NewMailReconciliationValidator()
	called := false
	snapshot := snapshotRunner(func(context.Context, func(context.Context, time.Time) error) error {
		called = true
		return nil
	})
	operation := impl.New(receipts{}, snapshot, validator)

	if _, err := operation.Search(nil, request); err == nil {
		t.Fatal("Search accepted a nil context")
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := operation.Search(canceled, request); !errors.Is(err, context.Canceled) {
		t.Fatalf("Search error = %v, want context.Canceled", err)
	}
	if called {
		t.Fatal("Search opened a snapshot for an invalid context")
	}
}
