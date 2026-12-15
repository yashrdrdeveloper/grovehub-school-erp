package impl_test

import (
	"context"
	"testing"

	bootstrapimpl "grovehub/launcher/internal/src/bootstrap/impl"
	"grovehub/launcher/internal/src/services"
	serviceconfigurationconstants "grovehub/launcher/internal/src/services/serviceconfiguration/constants"
	platformbootstrap "grovehub/libs/platform/bootstrap"
)

func TestValidateRegistrationsChecksCompleteOrderedGraph(t *testing.T) {
	build := func(context.Context) (platformbootstrap.Runtime, error) { return nil, nil }
	valid := []bootstrapimpl.ServiceRegistration{
		{Configuration: serviceConfig(serviceconfigurationconstants.Registry), Build: build},
		{Configuration: serviceConfig(serviceconfigurationconstants.Infrastructure), Build: build},
		{Configuration: serviceConfig(serviceconfigurationconstants.Foundation, serviceconfigurationconstants.Registry, serviceconfigurationconstants.Infrastructure), Build: build},
		{Configuration: serviceConfig(serviceconfigurationconstants.Integration, serviceconfigurationconstants.Infrastructure, serviceconfigurationconstants.Registry), DeferredDependencies: []string{serviceconfigurationconstants.Identity}, Build: build},
		{Configuration: serviceConfig(serviceconfigurationconstants.Identity, serviceconfigurationconstants.Foundation, serviceconfigurationconstants.Integration, serviceconfigurationconstants.Infrastructure, serviceconfigurationconstants.Registry), Build: build},
		{Configuration: serviceConfig(serviceconfigurationconstants.Audit, serviceconfigurationconstants.Infrastructure, serviceconfigurationconstants.Identity, serviceconfigurationconstants.Registry), Build: build},
	}
	if entries, _, err := bootstrapimpl.ValidateRegistrations(valid); err != nil || len(entries) != len(valid) {
		t.Fatalf("valid graph entries=%d err=%v", len(entries), err)
	}
	for name, mutate := range map[string]func([]bootstrapimpl.ServiceRegistration) []bootstrapimpl.ServiceRegistration{
		"missing service": func(v []bootstrapimpl.ServiceRegistration) []bootstrapimpl.ServiceRegistration { return v[:len(v)-1] },
		"duplicate registration": func(v []bootstrapimpl.ServiceRegistration) []bootstrapimpl.ServiceRegistration {
			return append(v, v[0])
		},
		"missing builder": func(v []bootstrapimpl.ServiceRegistration) []bootstrapimpl.ServiceRegistration {
			v[0].Build = nil
			return v
		},
		"unknown dependency": func(v []bootstrapimpl.ServiceRegistration) []bootstrapimpl.ServiceRegistration {
			v[2].Dependencies = []string{"missing"}
			return v
		},
		"self dependency": func(v []bootstrapimpl.ServiceRegistration) []bootstrapimpl.ServiceRegistration {
			v[2].Dependencies = []string{v[2].Name}
			return v
		},
		"duplicate dependency": func(v []bootstrapimpl.ServiceRegistration) []bootstrapimpl.ServiceRegistration {
			v[2].Dependencies = []string{serviceconfigurationconstants.Registry, serviceconfigurationconstants.Registry}
			return v
		},
		"missing deferred dependency": func(v []bootstrapimpl.ServiceRegistration) []bootstrapimpl.ServiceRegistration {
			v[3].DeferredDependencies = []string{"missing"}
			return v
		},
	} {
		t.Run(name, func(t *testing.T) {
			if entries, _, err := bootstrapimpl.ValidateRegistrations(mutate(append([]bootstrapimpl.ServiceRegistration(nil), valid...))); err == nil || entries != nil {
				t.Fatalf("invalid graph accepted: entries=%v err=%v", entries, err)
			}
		})
	}
}

func serviceConfig(name string, dependencies ...string) services.Configuration {
	return services.Configuration{Name: name, Dependencies: dependencies}
}
