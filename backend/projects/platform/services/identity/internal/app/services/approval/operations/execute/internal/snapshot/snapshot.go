package snapshot

import (
	"context"

	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/events/producers/resource/operations/changed"
)

// Reader captures the persisted resource state for the transactional audit.
type Reader interface {
	Read(ctx context.Context, request entity.ApprovalRequest) (changed.Snapshot, error)
}
