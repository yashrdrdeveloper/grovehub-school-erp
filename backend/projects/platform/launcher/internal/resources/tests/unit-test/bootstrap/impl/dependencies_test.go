package impl_test

import (
	"testing"

	"grovehub/launcher/internal/src/bootstrap/impl"
	"grovehub/services/infrastructure/client/messaging"
)

func TestDefaultServiceAdaptersRejectMissingDependencies(t *testing.T) {
	deps := impl.DefaultDependencies()
	if module, err := deps.NewInfrastructure(messaging.Config{}, nil, nil); module != nil || err == nil {
		t.Fatal("Infrastructure accepted missing database")
	}
	if module, err := deps.NewFoundation(nil, nil, nil); module != nil || err == nil {
		t.Fatal("Foundation accepted missing database")
	}
	if module, err := deps.NewIntegration(nil, nil, nil, nil); module != nil || err == nil {
		t.Fatal("Integration accepted missing database")
	}
	if module, err := deps.NewIdentity(nil, nil, nil, nil, nil); module != nil || err == nil {
		t.Fatal("Identity accepted missing database")
	}
	if module, err := deps.NewAudit(nil, nil, nil, nil); module != nil || err == nil {
		t.Fatal("Audit accepted missing database")
	}
}
