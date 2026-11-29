package bootstrap

import (
	"log/slog"

	"gorm.io/gorm"

	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/session"
	auditclient "grovehub/services/audit/client/producer"
	"grovehub/services/infrastructure/client/messaging"
	integrationconfig "grovehub/services/integration/internal/app/config"
)

// Dependencies specifies the typed inputs needed to construct the service runtime.
// Audit must use the same transaction-bound outbox as the business database.
type Dependencies struct {
	Logger      *slog.Logger
	DB          *gorm.DB
	Events      messaging.MessagingClient
	Audit       auditclient.Client
	DevAuth     integrationconfig.DevAuth
	TenantState []session.TenantStateLookup
}

type DevAuth = integrationconfig.DevAuth
type Service = platformbootstrap.RuntimeService[*gorm.DB, Dependencies, Runtime]
