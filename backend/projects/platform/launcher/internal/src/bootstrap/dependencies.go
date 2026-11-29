package bootstrap

import (
	"context"
	"log/slog"
	"net/http"
	"sync/atomic"

	"gorm.io/gorm"

	"grovehub/launcher/internal/src/server"
	"grovehub/libs/platform/session"
	"grovehub/services/audit"
	"grovehub/services/foundation"
	"grovehub/services/identity"
	"grovehub/services/infrastructure"
	"grovehub/services/integration"
)

// Dependencies contains service-owned runtime builders and external adapters.
// The Launcher controls ordering, cancellation and cleanup, not service construction.
type Dependencies struct {
	OpenDatabase          func(context.Context) (*gorm.DB, error)
	OpenAuditDatabase     func(context.Context, *gorm.DB) (*gorm.DB, func(), error)
	BuildInfrastructure   func(infrastructure.Dependencies) (infrastructure.Module, error)
	BuildFoundation       func(foundation.Dependencies) (foundation.Module, error)
	BuildIntegration      func(integration.Dependencies) (integration.Module, error)
	BuildIdentity         func(identity.Dependencies) (identity.Module, error)
	BuildAudit            func(audit.Dependencies) (audit.Module, error)
	StartTenantReconciler func(context.Context, *slog.Logger, *gorm.DB, session.TenantStateLookup) func()
	NewServer             func(string, http.Handler, *slog.Logger, *atomic.Bool) server.Server
}
