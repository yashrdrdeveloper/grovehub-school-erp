package impl

import (
	"context"
	"errors"
	errorconstants "grovehub/services/identity/internal/app/constants/error"
	"log/slog"
	"time"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/session"
	constants "grovehub/services/identity/internal/app/constants/authentication"
	repo "grovehub/services/identity/internal/app/repository/session"
	"grovehub/services/identity/internal/app/services/authentication/operations/reconciletenant"
)

type Worker struct {
	store  repo.ReconciliationStore
	lookup session.TenantStateLookup
	logger *slog.Logger
	cursor string
}

var _ reconciletenant.Worker = (*Worker)(nil)

func New(store repo.ReconciliationStore, lookup session.TenantStateLookup, logger *slog.Logger) reconciletenant.Worker {
	if utils.IsNull(logger) {
		logger = slog.Default()
	}
	return &Worker{store: store, lookup: lookup, logger: logger}
}

// Step is called serially. Failed tenants are retried on the next sweep,
// while unrelated tenants can continue. The database remains the durable
// source of pending work; restarting safely begins another sweep.
func (w *Worker) Step(ctx context.Context) error {
	if utils.IsNull(ctx) || utils.IsNull(w) || utils.IsNull(w.store) || utils.IsNull(w.lookup) {
		return errors.New(errorconstants.TenantReconciliationDependenciesRequiredMessage)
	}

	probe, cancel := context.WithTimeout(ctx, constants.ReconciliationOperationTimeout)
	tenants, err := w.store.ListTenants(probe, w.cursor, constants.ReconciliationBatchSize)
	cancel()
	if err != nil {
		return err
	}
	failed := false
	for _, tenant := range tenants {
		if err := ctx.Err(); err != nil {
			return err
		}
		probe, cancel := context.WithTimeout(ctx, constants.ReconciliationOperationTimeout)
		state, err := w.lookup(probe, tenant)
		cancel()
		if err == nil && state.Generation > 0 {
			write, cancel := context.WithTimeout(ctx, constants.ReconciliationOperationTimeout)
			_, err = w.store.RevokeBefore(write, tenant, state.Generation)
			cancel()
		} else {
			err = errors.New(errorconstants.TenantGenerationUnavailableMessage)
		}
		if err != nil {
			failed = true
		}
		w.cursor = tenant
	}
	if len(tenants) < constants.ReconciliationBatchSize {
		w.cursor = ""
	}
	if failed {
		return errors.New(errorconstants.TenantReconciliationIncompleteMessage)
	}
	return nil
}

func (w *Worker) Run(ctx context.Context) {
	if utils.IsNull(ctx) || utils.IsNull(w) || utils.IsNull(w.store) || utils.IsNull(w.lookup) {
		return
	}

	for ctx.Err() == nil {
		if err := w.Step(ctx); err != nil && ctx.Err() == nil {
			w.logger.Warn(constants.ReconciliationWarning)
		}
		timer := time.NewTimer(constants.ReconciliationInterval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}
