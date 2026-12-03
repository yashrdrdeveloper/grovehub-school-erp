package chain

import (
	"context"

	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/services/approval/operations/create/flows"
)

// Runner executes the creation chain in one tenant authority transaction.
type Runner interface {
	Run(ctx context.Context, flow flows.Create) (entity.ApprovalRequest, error)
}
