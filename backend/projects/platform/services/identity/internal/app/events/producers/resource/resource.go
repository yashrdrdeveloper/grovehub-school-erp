package resource

import (
	"context"
	"time"

	approvaldto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/entity"
)

type Recorder interface {
	Record(ctx context.Context, request entity.ApprovalRequest, before approvaldto.ResourceSnapshot, after approvaldto.ResourceSnapshot, at time.Time) error
}
