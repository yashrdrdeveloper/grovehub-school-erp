package impl

import (
	"context"

	integrationrepository "grovehub/services/integration/internal/app/repository/connection"
	"grovehub/services/integration/internal/app/repository/ownership"
)

func checkOwner(ctx context.Context, tenantID string, allowCallback bool) error {
	if err := ownership.Check(ctx, tenantID, allowCallback); err != nil {
		return integrationrepository.ErrConnectionNotFound
	}
	return nil
}
