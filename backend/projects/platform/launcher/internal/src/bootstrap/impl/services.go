package impl

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"grovehub/launcher/internal/src/bootstrap/helpers"
	"grovehub/libs/platform/session"
	"grovehub/services/audit"
	"grovehub/services/integration/client/auditpolicy"
	"grovehub/services/foundation"
	"grovehub/services/identity"
	"grovehub/services/infrastructure"
	messaging "grovehub/services/infrastructure/client/messaging"
	"grovehub/services/integration"
)

type serviceModules struct {
	infrastructure infrastructure.Module
	foundation     foundation.Module
	integration    integration.Module
	identity       identity.Module
	audit          audit.Module
	auditDB        *gorm.DB
}

func (b *builder) newServices(ctx context.Context, db *gorm.DB, tenantState session.TenantStateLookup, cleanup *helpers.Cleanup) (serviceModules, error) {
	var modules serviceModules
	var err error
	modules.infrastructure, err = b.dependencies.BuildInfrastructure(infrastructure.Dependencies{
		Config: messaging.DefaultMessaging(),
		DB:     db,
		Logger: b.logger,
	})
	if err != nil {
		return serviceModules{}, fmt.Errorf("initialize Infrastructure: %w", err)
	}

	cleanup.Add(func() {
		_ = modules.infrastructure.Close()
	})

	modules.foundation, err = b.dependencies.BuildFoundation(foundation.Dependencies{
		Logger: b.logger,
		DB:     db,
		Events: modules.infrastructure.EventStore(),
	})
	if err != nil {
		return serviceModules{}, fmt.Errorf("initialize Foundation: %w", err)
	}

	cleanup.Add(modules.foundation.Close)

	modules.integration, err = b.dependencies.BuildIntegration(integration.Dependencies{
		Logger:      b.logger,
		DB:          db,
		Events:      modules.infrastructure.MessagingClient(),
		Audit:       audit.NewProducer(modules.infrastructure.EventStore(), auditpolicy.Policy()),
		TenantState: []session.TenantStateLookup{tenantState},
	})
	if err != nil {
		return serviceModules{}, fmt.Errorf("initialize Integration: %w", err)
	}

	cleanup.Add(modules.integration.Close)

	modules.identity, err = b.dependencies.BuildIdentity(identity.Dependencies{
		Logger:      b.logger,
		DB:          db,
		Foundation:  modules.foundation.Client(),
		Integration: modules.integration.Client(),
		Events:      modules.infrastructure.EventStore(),
		TenantState: []session.TenantStateLookup{tenantState},
	})
	if err != nil {
		return serviceModules{}, fmt.Errorf("initialize Identity: %w", err)
	}

	cleanup.Add(modules.identity.Close)

	auditCtx, cancelAudit := context.WithTimeout(ctx, 5*time.Second)
	auditDB, closeAuditDB, err := b.dependencies.OpenAuditDatabase(auditCtx, db)
	cancelAudit()
	if err != nil {
		return serviceModules{}, err
	}

	cleanup.Add(closeAuditDB)
	modules.auditDB = auditDB
	modules.audit, err = b.dependencies.BuildAudit(audit.Dependencies{
		Logger: b.logger,
		DB:     auditDB,
		Events: modules.infrastructure.MessagingClient(),
		Access: modules.identity,
	})
	if err != nil {
		return serviceModules{}, fmt.Errorf("initialize Audit: %w", err)
	}

	cleanup.Add(modules.audit.Close)
	return modules, nil
}
