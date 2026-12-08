package account

import (
	"context"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	"time"
)

type StatusChange struct {
	TenantID  string
	AccountID string
	Version   int64
	Before    domainconstants.AccountStatus
	After     domainconstants.AccountStatus
	UpdatedAt time.Time
}

// StatusWriter intentionally cannot change legacy or normalized role assignments.
type StatusWriter interface {
	ChangeStatus(ctx context.Context, request StatusChange) error
}
