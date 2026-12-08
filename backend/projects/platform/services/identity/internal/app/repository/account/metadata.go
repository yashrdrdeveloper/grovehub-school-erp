package account

import (
	"context"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	"time"
)

type MetadataUpdate struct {
	TenantID      string
	AccountID     string
	Version       int64
	Status        domainconstants.AccountStatus
	Username      string
	SearchDetails string
	UpdatedAt     time.Time
}

type MetadataWriter interface {
	UpdateMetadata(ctx context.Context, request MetadataUpdate) error
}
