package bootstrap

import (
	"grovehub/libs/platform/authorization"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/services/foundation/internal/app/accessor/infrastructure"
	"log/slog"

	"gorm.io/gorm"
)

// Dependencies specifies the typed inputs needed to construct the service runtime.
type Dependencies struct {
	// Logger is retained for compatibility with the Launcher composition contract.
	Logger        *slog.Logger
	DB            *gorm.DB
	Events        infrastructure.EventStore
	Authorization authorization.Verifier
}

type Bootstrap = platformbootstrap.Bootstrap[Dependencies, Runtime]
