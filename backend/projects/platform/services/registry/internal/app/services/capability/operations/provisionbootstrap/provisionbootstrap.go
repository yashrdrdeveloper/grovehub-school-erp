package provisionbootstrap

import (
	"context"
	coreutils "grovehub/libs/core/utils"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/scope"
	capabilityrepo "grovehub/services/registry/internal/app/repository/capability"
	capabilityservice "grovehub/services/registry/internal/app/services/capability"
	"grovehub/services/registry/internal/app/services/capability/constants"
	"grovehub/services/registry/internal/app/services/capability/helpers"
	"strings"
)

type ProvisionBootstrapOperation struct{ repository capabilityrepo.Repository }

func New(repo capabilityrepo.Repository) *ProvisionBootstrapOperation {
	return &ProvisionBootstrapOperation{repository: repo}
}

func (operation *ProvisionBootstrapOperation) ProvisionBootstrap(ctx context.Context, definitions []platformbootstrap.CapabilityDefinition) error {
	if operation == nil || coreutils.IsNull(operation.repository) || coreutils.IsNull(ctx) || ctx.Err() != nil {
		return capabilityservice.ErrInvalidRegistration
	}
	values := make([]capabilityrepo.Registration, 0, len(definitions))
	seen := make(map[string]struct{}, len(definitions))
	for _, definition := range definitions {
		if strings.HasPrefix(definition.Code, constants.RegistryCapabilityNamespacePrefix) {
			continue
		}
		level := scope.Level(definition.Scope)
		if !helpers.ValidCode(definition.Code) || (level != scope.Platform && level != scope.Project && level != scope.Tenant) {
			return capabilityservice.ErrInvalidRegistration
		}
		if _, exists := seen[definition.Code]; exists {
			return capabilityservice.ErrInvalidRegistration
		}
		seen[definition.Code] = struct{}{}
		values = append(values, capabilityrepo.Registration{Code: definition.Code, Scope: level})
	}
	if len(values) == 0 {
		return nil
	}
	_, err := operation.repository.RegisterBootstrap(ctx, values)
	return err
}
