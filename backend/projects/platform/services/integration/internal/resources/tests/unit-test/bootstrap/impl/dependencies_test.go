package impl_test

import (
	"context"
	"strings"
	"testing"

	"gorm.io/gorm"

	"grovehub/libs/platform/session"
	"grovehub/services/infrastructure/client/messaging"
	"grovehub/services/integration"
)

type configuredMessaging struct {
	messaging.Client
}

type configuredStore struct{ messaging.EventStore }

func (configuredStore) Enqueue(context.Context, messaging.Event) error { return nil }

func TestIntegrationBootstrapRejectsMissingDependencies(t *testing.T) {
	valid := integration.Dependencies{
		DB:         &gorm.DB{},
		Events:     configuredMessaging{},
		EventStore: configuredStore{},
	}
	lookup := func(context.Context, string) (session.TenantState, error) {
		return session.TenantState{}, nil
	}
	for _, tc := range []struct {
		name   string
		update func(*integration.Dependencies)
		want   string
	}{
		{"database", func(d *integration.Dependencies) { d.DB = nil }, "requires a database"},
		{"messaging", func(d *integration.Dependencies) { d.Events = nil }, "requires Infrastructure messaging"},
		{"event store", func(d *integration.Dependencies) { d.EventStore = nil }, "requires an Infrastructure event store"},
		{"duplicate lookups", func(d *integration.Dependencies) { d.TenantState = []session.TenantStateLookup{lookup, lookup} }, "invalid tenant lookup"},
		{"nil lookup", func(d *integration.Dependencies) { d.TenantState = []session.TenantStateLookup{nil} }, "invalid tenant lookup"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := valid
			tc.update(&input)
			runtime, err := integration.Bootstrap().Build(input)
			if runtime != nil || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q, got %v", tc.want, err)
			}
		})
	}
}
