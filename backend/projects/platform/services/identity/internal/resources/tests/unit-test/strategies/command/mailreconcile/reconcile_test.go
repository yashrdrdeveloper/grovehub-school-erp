package mailreconcile_test

import (
	"context"
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	integrationaccessor "grovehub/services/identity/internal/app/accessor/integration"
	"grovehub/services/identity/internal/app/strategies/command/mailreconcile"
	"grovehub/services/identity/internal/app/strategies/command/mailreconcile/constants"
)

type receiptSearch func(context.Context, integrationaccessor.SearchRequest) (integrationaccessor.ReceiptReport, error)

func (search receiptSearch) Search(ctx context.Context, request integrationaccessor.SearchRequest) (integrationaccessor.ReceiptReport, error) {
	return search(ctx, request)
}

func TestReconcileScopeCursorAndPageFailures(t *testing.T) {
	ctx := context.Background()
	valid := integrationaccessor.SearchRequest{TenantID: "school", Limit: constants.MinimumRowLimit}
	if _, err := mailreconcile.Reconcile(ctx, nil, nil, valid); err == nil {
		t.Fatal("nil dependencies accepted")
	}
	db, mock, closeDB := newReconcileDB(t)
	defer closeDB()
	client := receiptSearch(func(context.Context, integrationaccessor.SearchRequest) (integrationaccessor.ReceiptReport, error) {
		return integrationaccessor.ReceiptReport{}, nil
	})

	invalidCursor := valid
	invalidCursor.After = "not-a-uuid"
	if _, err := mailreconcile.Reconcile(ctx, db, client, invalidCursor); err == nil {
		t.Fatal("invalid cursor accepted")
	}

	mock.ExpectQuery(regexp.QuoteMeta("SELECT i.id::text AS delivery_id")).
		WithArgs(valid.TenantID, "00000000-0000-0000-0000-000000000000", constants.BatchSize).
		WillReturnError(errors.New("query failed"))
	if _, err := mailreconcile.Reconcile(ctx, db, client, valid); err == nil {
		t.Fatal("delivery query failure was ignored")
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := mailreconcile.Reconcile(canceled, db, client, valid); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled operation error=%v", err)
	}
}

func TestReconcileReceiptFailureAndFilteredInvitation(t *testing.T) {
	request := integrationaccessor.SearchRequest{TenantID: "school", Limit: constants.MinimumRowLimit}
	db, mock, closeDB := newReconcileDB(t)
	defer closeDB()
	mock.ExpectQuery(regexp.QuoteMeta("SELECT i.id::text AS delivery_id")).
		WithArgs(request.TenantID, "00000000-0000-0000-0000-000000000000", constants.BatchSize).
		WillReturnRows(emptyDeliveryRows())
	clientFailure := receiptSearch(func(context.Context, integrationaccessor.SearchRequest) (integrationaccessor.ReceiptReport, error) {
		return integrationaccessor.ReceiptReport{}, errors.New("Integration unavailable")
	})
	if _, err := mailreconcile.Reconcile(context.Background(), db, clientFailure, request); err == nil {
		t.Fatal("receipt client failure was ignored")
	}

	mock.ExpectQuery(regexp.QuoteMeta("SELECT i.id::text AS delivery_id")).
		WithArgs(request.TenantID, "00000000-0000-0000-0000-000000000000", constants.BatchSize).
		WillReturnRows(sqlmock.NewRows([]string{"delivery_id", "account_id", "purpose", "sent_at", "suppressed_at", "suppression_reason", "lease_until"}).
			AddRow("00000000-0000-0000-0000-000000000001", "00000000-0000-0000-0000-000000000002", "ACCOUNT_SETUP", nil, nil, nil, nil))
	emptyClient := receiptSearch(func(context.Context, integrationaccessor.SearchRequest) (integrationaccessor.ReceiptReport, error) {
		return integrationaccessor.ReceiptReport{TenantID: request.TenantID}, nil
	})
	result, err := mailreconcile.Reconcile(context.Background(), db, emptyClient, request)
	if err != nil || len(result.Rows) != 0 {
		t.Fatalf("filtered invitation result=%+v err=%v", result, err)
	}
}

func TestReconcileRejectsReceiptScopeAndOutOfOrderPage(t *testing.T) {
	ctx := context.Background()
	request := integrationaccessor.SearchRequest{TenantID: "school", Limit: constants.MinimumRowLimit}
	db, mock, closeDB := newReconcileDB(t)
	defer closeDB()
	mock.ExpectQuery(regexp.QuoteMeta("SELECT i.id::text AS delivery_id")).
		WithArgs(request.TenantID, "00000000-0000-0000-0000-000000000000", constants.BatchSize).
		WillReturnRows(emptyDeliveryRows())
	wrongScope := receiptSearch(func(context.Context, integrationaccessor.SearchRequest) (integrationaccessor.ReceiptReport, error) {
		return integrationaccessor.ReceiptReport{TenantID: "other"}, nil
	})
	if _, err := mailreconcile.Reconcile(ctx, db, wrongScope, request); err == nil {
		t.Fatal("receipt response from another tenant accepted")
	}

	request.After = "00000000-0000-0000-0000-000000000001"
	mock.ExpectQuery(regexp.QuoteMeta("SELECT i.id::text AS delivery_id")).
		WithArgs(request.TenantID, request.After, constants.BatchSize).
		WillReturnRows(emptyDeliveryRows())
	ordered := receiptSearch(func(context.Context, integrationaccessor.SearchRequest) (integrationaccessor.ReceiptReport, error) {
		return integrationaccessor.ReceiptReport{TenantID: request.TenantID, Receipts: []integrationaccessor.Receipt{{DeliveryID: request.After}}}, nil
	})
	if _, err := mailreconcile.Reconcile(ctx, db, ordered, request); err == nil {
		t.Fatal("out-of-order receipt was accepted")
	}
}

func TestReconcilePaginatesWithOneRowLookahead(t *testing.T) {
	request := integrationaccessor.SearchRequest{TenantID: "school", Limit: 1}
	db, mock, closeDB := newReconcileDB(t)
	defer closeDB()
	mock.ExpectQuery(regexp.QuoteMeta("SELECT i.id::text AS delivery_id")).
		WithArgs(request.TenantID, "00000000-0000-0000-0000-000000000000", constants.BatchSize).
		WillReturnRows(emptyDeliveryRows())
	client := receiptSearch(func(context.Context, integrationaccessor.SearchRequest) (integrationaccessor.ReceiptReport, error) {
		return integrationaccessor.ReceiptReport{TenantID: request.TenantID, Receipts: []integrationaccessor.Receipt{
			{DeliveryID: "00000000-0000-0000-0000-000000000001"},
			{DeliveryID: "00000000-0000-0000-0000-000000000002"},
		}}, nil
	})
	result, err := mailreconcile.Reconcile(context.Background(), db, client, request)
	if err != nil || len(result.Rows) != 1 || result.NextCursor != "00000000-0000-0000-0000-000000000001" {
		t.Fatalf("result=%+v err=%v", result, err)
	}
}

func newReconcileDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock, func()) {
	t.Helper()
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB, PreferSimpleProtocol: true}), &gorm.Config{})
	if err != nil {
		_ = sqlDB.Close()
		t.Fatal(err)
	}
	return db, mock, func() { _ = sqlDB.Close() }
}

func emptyDeliveryRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{"delivery_id", "account_id", "purpose", "sent_at", "suppressed_at", "suppression_reason", "lease_until"})
}

var _ integrationaccessor.MailClient = receiptSearch(nil)
