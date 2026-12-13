package impl_test

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	coredatabase "grovehub/libs/core/database"
	"grovehub/services/foundation/internal/app/accessor/infrastructure"
	errorconstants "grovehub/services/foundation/internal/app/constants/error"
	eventconstants "grovehub/services/foundation/internal/app/constants/events"
	"grovehub/services/foundation/internal/app/events/producers/person/operations/changed/flows"
	changedimpl "grovehub/services/foundation/internal/app/events/producers/person/operations/changed/impl"
	strategies "grovehub/services/foundation/internal/app/events/producers/person/operations/changed/strategies/impl"
	"grovehub/services/foundation/internal/resources/tests/helpers/person"
)

type outbox struct{ calls int }

func (store *outbox) Enqueue(context.Context, infrastructure.Event) error {
	store.calls++
	return nil
}

func TestTransactionalStoreRequiresTheBusinessTransaction(t *testing.T) {
	store := &outbox{}
	operation := changedimpl.New(strategies.New(), changedimpl.NewTransactionalStore(store))
	change := person.Response()
	ctx := person.Execution(context.Background())
	if err := operation.Execute(ctx, flows.Change{Operation: eventconstants.Created, New: &change}); !errors.Is(err, errorconstants.ErrFoundationEventTransactionRequired) {
		t.Fatalf("event store accepted publication outside a transaction: %v", err)
	}
	if store.calls != 0 {
		t.Fatal("outbox was called without a business transaction")
	}

	raw, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: raw}), &gorm.Config{DisableAutomaticPing: true})
	if err != nil {
		t.Fatal(err)
	}
	unit := coredatabase.NewUnitOfWork(db)
	mock.ExpectBegin()
	mock.ExpectCommit()
	if err := unit.Run(ctx, func(tx context.Context) error {
		return operation.Execute(tx, flows.Change{Operation: eventconstants.Created, New: &change})
	}); err != nil {
		t.Fatal(err)
	}
	if store.calls != 1 {
		t.Fatalf("transactional event was not enqueued exactly once: %d", store.calls)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
	if changedimpl.NewTransactionalStore(nil) != nil {
		t.Fatal("missing event store should remain missing")
	}
}
