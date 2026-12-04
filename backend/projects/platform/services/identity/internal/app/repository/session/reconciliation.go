package session

import "context"

// ReconciliationStore operates on stale tenant session generations.
type ReconciliationStore interface {
	ListTenants(ctx context.Context, after string, limit int) ([]string, error)
	RevokeBefore(ctx context.Context, tenant string, generation int64) (int64, error)
}
