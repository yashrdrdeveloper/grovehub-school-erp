package impl

import (
	"context"
	"fmt"
	"grovehub/launcher/internal/src/services"
	serviceconfigurationconstants "grovehub/launcher/internal/src/services/serviceconfiguration/constants"
	platformbootstrap "grovehub/libs/platform/bootstrap"
)

type ServiceRegistration struct {
	services.Configuration
	DeferredDependencies []string
	Build                func(context.Context) (platformbootstrap.Runtime, error)
}

func ValidateRegistrations(registrations []ServiceRegistration) ([]platformbootstrap.Entry, []services.Configuration, error) {
	seen := make(map[string]bool, len(registrations))
	byName := make(map[string]ServiceRegistration, len(registrations))
	for _, r := range registrations {
		if r.Name == "" || seen[r.Name] || r.Build == nil {
			return nil, nil, fmt.Errorf("invalid service registration %q", r.Name)
		}
		seen[r.Name], byName[r.Name] = true, r
	}
	for _, required := range []string{serviceconfigurationconstants.Registry, serviceconfigurationconstants.Infrastructure, serviceconfigurationconstants.Foundation, serviceconfigurationconstants.Integration, serviceconfigurationconstants.Identity, serviceconfigurationconstants.Audit} {
		if !seen[required] {
			return nil, nil, fmt.Errorf("required service registration %q is missing", required)
		}
	}
	seen = make(map[string]bool, len(registrations))
	entries := make([]platformbootstrap.Entry, 0, len(registrations))
	configs := make([]services.Configuration, 0, len(registrations))
	for _, r := range registrations {
		if r.Name == "" || seen[r.Name] || r.Build == nil {
			return nil, nil, fmt.Errorf("invalid service registration %q", r.Name)
		}
		dependencies := make(map[string]bool, len(r.Dependencies)+len(r.DeferredDependencies))
		for _, dep := range r.Dependencies {
			if dep == r.Name || dependencies[dep] {
				return nil, nil, fmt.Errorf("service %s has invalid duplicate or self dependency %s", r.Name, dep)
			}
			dependencies[dep] = true
			if !seen[dep] {
				return nil, nil, fmt.Errorf("service %s requires earlier dependency %s", r.Name, dep)
			}
		}
		for _, dep := range r.DeferredDependencies {
			if dep == r.Name || dependencies[dep] {
				return nil, nil, fmt.Errorf("service %s has invalid duplicate or self deferred dependency %s", r.Name, dep)
			}
			dependencies[dep] = true
			if target, ok := byName[dep]; !ok || target.Build == nil {
				return nil, nil, fmt.Errorf("service %s has unknown deferred dependency %s", r.Name, dep)
			}
		}
		seen[r.Name] = true
		configuration := r.Configuration
		configuration.DeferredDependencies = append([]string(nil), r.DeferredDependencies...)
		configs = append(configs, configuration)
		entries = append(entries, platformbootstrap.Entry{Name: r.Name, Build: r.Build})
	}
	return entries, configs, nil
}
