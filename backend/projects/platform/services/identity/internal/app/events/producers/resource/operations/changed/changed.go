package changed

import (
	"context"
	"time"

	approvaldto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/entity"
)

type Operation interface {
	Record(context.Context, entity.ApprovalRequest, approvaldto.ResourceSnapshot, approvaldto.ResourceSnapshot, time.Time) error
}
