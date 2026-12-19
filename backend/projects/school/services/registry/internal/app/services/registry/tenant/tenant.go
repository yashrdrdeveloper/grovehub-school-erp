// Package tenant defines School Registry tenant use cases.
package tenant

import (
	"context"

	tenantdto "grovehub/services/registry/client/tenant/dto"
)

type Service interface {
	Get(context.Context, tenantdto.GetRequest) (tenantdto.Response, error)
	Create(context.Context, tenantdto.CreateRequest) (tenantdto.Response, error)
	ChangeStatus(context.Context, tenantdto.StatusRequest) (tenantdto.Response, error)
}
