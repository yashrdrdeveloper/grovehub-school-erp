package bootstrap

import (
	"log/slog"

	"gorm.io/gorm"

	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/session"
	"grovehub/services/infrastructure/client/messaging"
	mailclient "grovehub/services/integration/client/mail"
	integrationconfig "grovehub/services/integration/internal/app/config"
)

// Dependencies specifies the typed inputs needed to construct the service runtime.
// Audit must use the same transaction-bound outbox as the business database.
type Dependencies struct {
	Logger      *slog.Logger
	DB          *gorm.DB
	Events      messaging.MessagingClient
	EventStore  messaging.EventStore
	DevAuth     integrationconfig.DevAuth
	TenantState []session.TenantStateLookup
	MailJobs    mailclient.JobReader
}

type DevAuth = integrationconfig.DevAuth
type Bootstrap = platformbootstrap.Bootstrap[Dependencies, Runtime]
