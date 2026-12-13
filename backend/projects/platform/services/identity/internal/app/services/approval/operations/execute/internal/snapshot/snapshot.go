package snapshot

import (
	"context"

	approvaldto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/entity"
)

// Reader captures the persisted resource state for the transactional audit.
type Reader interface {
	Read(ctx context.Context, request entity.ApprovalRequest) (approvaldto.ResourceSnapshot, error)
}
