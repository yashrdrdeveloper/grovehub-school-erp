package bootstrap

import (
	"log/slog"

	"gorm.io/gorm"

	platformbootstrap "grovehub/libs/platform/bootstrap"
	identitypermissions "grovehub/services/identity/client/permissions"
	"grovehub/services/infrastructure/client/messaging"
)

// Dependencies specifies the typed inputs needed to construct the service runtime.
type Dependencies struct {
	Logger   *slog.Logger
	DB       *gorm.DB
	Events   messaging.MessagingClient
	Identity identitypermissions.Client
}

type Service = platformbootstrap.RuntimeService[*gorm.DB, Dependencies, Runtime]
