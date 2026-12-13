package impl

import (
	"context"

	coredatabase "grovehub/libs/core/database"
	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/services/foundation/internal/app/accessor/infrastructure"
	errorconstants "grovehub/services/foundation/internal/app/constants/error"
	changed "grovehub/services/foundation/internal/app/events/producers/person/operations/changed"
	eventflows "grovehub/services/foundation/internal/app/events/producers/person/operations/changed/flows"
	"grovehub/services/foundation/internal/app/events/producers/person/operations/changed/helpers"
	"grovehub/services/foundation/internal/app/events/producers/person/operations/changed/strategies"
)

type operation struct {
	strategy strategies.ChangedStrategy
	store    infrastructure.EventStore
}

type transactionalStore struct{ store infrastructure.EventStore }

var _ infrastructure.EventStore = (*transactionalStore)(nil)

// NewTransactionalStore ensures mutation events use their business transaction.
func NewTransactionalStore(store infrastructure.EventStore) infrastructure.EventStore {
	if utils.IsNull(store) {
		return nil
	}
	return &transactionalStore{store: store}
}

func (store *transactionalStore) Enqueue(ctx context.Context, event infrastructure.Event) error {
	if utils.IsNull(ctx) || ctx.Err() != nil || utils.IsNull(store) || utils.IsNull(store.store) || !coredatabase.TransactionActive(ctx) {
		return errorconstants.ErrFoundationEventTransactionRequired
	}
	return store.store.Enqueue(ctx, event)
}

var _ changed.Operation = (*operation)(nil)

func New(strategy strategies.ChangedStrategy, store infrastructure.EventStore) changed.Operation {
	return &operation{strategy: strategy, store: store}
}

func (operation *operation) Execute(ctx context.Context, change eventflows.Change) error {
	if utils.IsNull(operation) || utils.IsNull(operation.strategy) || utils.IsNull(operation.store) ||
		utils.IsNull(ctx) || ctx.Err() != nil {
		return coreevents.ErrIncompleteRules
	}
	return coreevents.Run(ctx, change, coreevents.Rules[eventflows.Change, infrastructure.Event]{
		ShouldEmit: operation.strategy.ShouldEmit,
		Build:      operation.strategy.Build,
		Enqueue: func(ctx context.Context, event infrastructure.Event) error {
			execution, ok := scope.From(ctx)
			if !ok || scope.ValidateExecution(execution) != nil {
				return scope.ErrDenied
			}
			if err := operation.store.Enqueue(ctx, event); err != nil {
				return err
			}
			// Only verified tenant-user execution creates an account-attributed
			// Audit occurrence. Other execution principals never get an invented actor.
			auditRequired := execution.Target.Level == scope.Tenant && execution.PrincipalType == scope.User
			if !auditRequired {
				return nil
			}
			auditEvent, err := helpers.BuildAuditMessage(ctx, execution, change)
			if err != nil {
				return err
			}
			return operation.store.Enqueue(ctx, auditEvent)
		},
	})
}
