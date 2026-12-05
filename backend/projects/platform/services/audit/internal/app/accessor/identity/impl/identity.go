package impl

import (
	"context"

	"grovehub/services/audit/internal/app/accessor/identity"
	identitypermissions "grovehub/services/identity/client/permissions"
)

type accessor struct{ client identitypermissions.Client }

var _ identity.Accessor = (*accessor)(nil)

func New(client identitypermissions.Client) identity.Accessor {
	return &accessor{client: client}
}

func (a *accessor) Check(ctx context.Context, request identity.CheckRequest) (identity.CheckResponse, error) {
	return a.client.Check(ctx, request)
}
