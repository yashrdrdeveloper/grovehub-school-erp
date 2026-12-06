package impl_test

import (
	"context"
	"strings"
	"testing"

	"gorm.io/gorm"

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
	for _, tc := range []struct {
		name   string
		update func(*integration.Dependencies)
		want   string
	}{
		{"database", func(d *integration.Dependencies) { d.DB = nil }, "requires a database"},
		{"messaging", func(d *integration.Dependencies) { d.Events = nil }, "requires Infrastructure messaging"},
		{"event store", func(d *integration.Dependencies) { d.EventStore = nil }, "requires an Infrastructure event store"},
		{"registry", func(d *integration.Dependencies) { d.Registry = nil }, "requires Registry authorization and tenant state"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := valid
			tc.update(&input)
			runtime, err := integration.Bootstrap().Build(context.Background(), input)
			if runtime != nil || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q, got %v", tc.want, err)
			}
		})
	}
}
