package entitlement

import (
	"context"
	"grovehub/services/identity/client/projectcatalog"
)

type EntitlementSetter interface {
	SetEntitlement(context.Context, projectcatalog.EntitlementRequest) (projectcatalog.EntitlementResult, error)
}
