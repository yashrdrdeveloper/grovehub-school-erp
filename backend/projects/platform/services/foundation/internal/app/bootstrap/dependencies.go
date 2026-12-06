package bootstrap

import (
	"log/slog"

	"gorm.io/gorm"
	"grovehub/libs/platform/authorization"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/services/foundation/internal/app/accessor/infrastructure"
)

// Dependencies specifies the typed inputs needed to construct the service runtime.
type Dependencies struct {
	Logger        *slog.Logger
	DB            *gorm.DB
	Events        infrastructure.EventStore
	Authorization authorization.Verifier
}

type Bootstrap = platformbootstrap.Bootstrap[Dependencies, Runtime]
