package impl

import (
	"grovehub/launcher/internal/src/bootstrap"
	serverimpl "grovehub/launcher/internal/src/server/impl"
	"grovehub/services/audit"
	"grovehub/services/foundation"
	"grovehub/services/identity"
	"grovehub/services/infrastructure"
	"grovehub/services/integration"
)

// DefaultDependencies is the production composition root. Runtime construction
// comes directly from each service's typed bootstrap registration.
func DefaultDependencies() bootstrap.Dependencies {
	return bootstrap.Dependencies{
		OpenDatabase:          NewPostgresDB,
		OpenAuditDatabase:     NewAuditPostgresDB,
		BuildInfrastructure:   infrastructure.Bootstrap().Build,
		BuildFoundation:       foundation.Bootstrap().Build,
		BuildIntegration:      integration.Bootstrap().Build,
		BuildIdentity:         identity.Bootstrap().Build,
		BuildAudit:            audit.Bootstrap().Build,
		StartTenantReconciler: identity.StartTenantSessionReconciler,
		NewServer:             serverimpl.New,
	}
}
