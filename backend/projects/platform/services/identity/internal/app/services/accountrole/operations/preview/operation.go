package preview

import (
	"context"

	dto "grovehub/services/identity/internal/app/dto/accountrole"
)

// Operation previews a proposed account-role replacement without mutation.
type Operation interface {
	Execute(ctx context.Context, accountID string, request dto.Replace) (dto.Preview, error)
}
