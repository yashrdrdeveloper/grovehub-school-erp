package impl_test

import (
	"context"
	"strings"
	"testing"

	"gorm.io/gorm"

	"grovehub/libs/platform/session"
	"grovehub/services/infrastructure/client/messaging"
	integrationbootstrap "grovehub/services/integration/bootstrap"
)

type configuredMessaging struct {
	messaging.Client
}

type configuredStore struct{ messaging.EventStore }

func (configuredStore) Enqueue(context.Context, messaging.Event) error { return nil }

func TestIntegrationBootstrapRejectsMissingDependencies(t *testing.T) {
	valid := integrationbootstrap.Dependencies{
		DB:         &gorm.DB{},
		Events:     configuredMessaging{},
		EventStore: configuredStore{},
		Identity:   integrationbootstrap.NewIdentityAccessor(func() session.AccessVerifier { return nil }),
	}
	for _, tc := range []struct {
		name   string
		update func(*integrationbootstrap.Dependencies)
		want   string
	}{
		{"database", func(d *integrationbootstrap.Dependencies) { d.DB = nil }, "requires a database"},
		{"messaging", func(d *integrationbootstrap.Dependencies) { d.Events = nil }, "requires Infrastructure messaging"},
		{"event store", func(d *integrationbootstrap.Dependencies) { d.EventStore = nil }, "requires an Infrastructure event store"},
		{"registry", func(d *integrationbootstrap.Dependencies) { d.Registry = nil }, "requires Registry authorization and tenant state"},
		{"identity", func(d *integrationbootstrap.Dependencies) { d.Identity = nil }, "requires Identity session verification"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := valid
			tc.update(&input)
			runtime, err := integrationbootstrap.New().Build(context.Background(), input)
			if runtime != nil || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q, got %v", tc.want, err)
			}
		})
	}
}
