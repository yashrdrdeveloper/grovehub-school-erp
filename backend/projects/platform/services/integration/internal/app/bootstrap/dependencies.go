package bootstrap

import (
	"log/slog"

	"gorm.io/gorm"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/services/infrastructure/client/messaging"
	"grovehub/services/integration/internal/app/accessor/identity"
	"grovehub/services/integration/internal/app/accessor/registry"
	integrationconfig "grovehub/services/integration/internal/app/config"
)

// Dependencies specifies the typed inputs needed to construct the service runtime.
// Audit must use the same transaction-bound outbox as the business database.
type Dependencies struct {
	Logger     *slog.Logger
	DB         *gorm.DB
	Events     messaging.MessagingClient
	EventStore messaging.EventStore
	DevAuth    integrationconfig.DevAuth
	Registry   registry.Accessor
	Identity   identity.Accessor
}

type DevAuth = integrationconfig.DevAuth
type Bootstrap = platformbootstrap.Bootstrap[Dependencies, Runtime]
