package impl_test

import (
	"testing"

	"grovehub/launcher/internal/src/bootstrap/impl"
	"grovehub/services/audit"
	"grovehub/services/foundation"
	"grovehub/services/identity"
	"grovehub/services/infrastructure"
	"grovehub/services/integration"
)

func TestDefaultServiceAdaptersRejectMissingDependencies(t *testing.T) {
	deps := impl.DefaultDependencies()
	if module, err := deps.BuildInfrastructure(infrastructure.Dependencies{}); module != nil || err == nil {
		t.Fatal("Infrastructure accepted missing database")
	}
	if module, err := deps.BuildFoundation(foundation.Dependencies{}); module != nil || err == nil {
		t.Fatal("Foundation accepted missing database")
	}
	if module, err := deps.BuildIntegration(integration.Dependencies{}); module != nil || err == nil {
		t.Fatal("Integration accepted missing database")
	}
	if module, err := deps.BuildIdentity(identity.Dependencies{}); module != nil || err == nil {
		t.Fatal("Identity accepted missing database")
	}
	if module, err := deps.BuildAudit(audit.Dependencies{}); module != nil || err == nil {
		t.Fatal("Audit accepted missing database")
	}
}
