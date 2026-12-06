package bootstrap

import (
	"gorm.io/gorm"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/services/infrastructure/client/messaging"
	"log/slog"
)

// Dependencies specifies the typed inputs needed to construct the service runtime.
type Dependencies struct {
	Config messaging.Config
	DB     *gorm.DB
	Logger *slog.Logger
}

type Bootstrap = platformbootstrap.Bootstrap[Dependencies, Runtime]
