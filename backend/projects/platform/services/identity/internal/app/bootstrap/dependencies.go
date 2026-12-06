package bootstrap

import (
	"log/slog"

	"gorm.io/gorm"

	platformbootstrap "grovehub/libs/platform/bootstrap"
	person "grovehub/services/foundation/client/person"
	"grovehub/services/identity/internal/app/accessor/registry"
	"grovehub/services/infrastructure/client/messaging"
	connection "grovehub/services/integration/client/connection"
)

// Dependencies specifies the typed inputs needed to construct the service runtime.
type Dependencies struct {
	Logger      *slog.Logger
	DB          *gorm.DB
	Foundation  person.Client
	Integration connection.Client
	Events      messaging.EventStore
	Registry    registry.Accessor
}

type Bootstrap = platformbootstrap.Bootstrap[Dependencies, Runtime]
