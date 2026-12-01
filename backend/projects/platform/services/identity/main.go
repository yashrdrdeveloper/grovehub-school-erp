// Package identity exposes the service bootstrap and explicit client capabilities.
package identity

import (
	"context"
	"log/slog"

	"gorm.io/gorm"

	"grovehub/libs/platform/session"
	"grovehub/services/identity/client/invitation"
	"grovehub/services/identity/internal/app/bootstrap"
	bootstrapimpl "grovehub/services/identity/internal/app/bootstrap/impl"
)

type Module = bootstrap.Runtime
type Dependencies = bootstrap.Dependencies
type Service = bootstrap.Service

// Bootstrap is the common typed service entry point.
func Bootstrap() Service {
	return bootstrapimpl.NewServiceBootstrap()
}

func NewInvitationDeliveryReader(db *gorm.DB) invitation.DeliveryReader {
	return bootstrapimpl.NewInvitationDeliveryReader(db)
}

func StartTenantSessionReconciler(parent context.Context, logger *slog.Logger, db *gorm.DB, lookup session.TenantStateLookup) func() {
	return bootstrapimpl.StartTenantSessionReconciler(parent, logger, db, lookup)
}
