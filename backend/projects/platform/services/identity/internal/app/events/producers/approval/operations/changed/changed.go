package changed

import (
	"context"

	"grovehub/services/identity/internal/app/entity"
)

type Operation interface {
	Record(context.Context, string, *entity.ApprovalRequest, entity.ApprovalRequest) error
}
