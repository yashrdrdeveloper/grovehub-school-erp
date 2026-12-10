package impl

import (
	"context"
	corepipeline "grovehub/libs/core/pipeline"
	coreutils "grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	capabilityrepo "grovehub/services/registry/internal/app/repository/capability"
	capabilityservice "grovehub/services/registry/internal/app/services/capability"
	"grovehub/services/registry/internal/app/services/capability/constants"
	"grovehub/services/registry/internal/app/services/capability/helpers"
	"grovehub/services/registry/internal/app/services/capability/operations/provisionbootstrap/flows"
	"grovehub/services/registry/internal/app/services/capability/operations/provisionbootstrap/strategies"
	"strings"
)

type BootstrapProvisioner struct{ repository capabilityrepo.Repository }

var _ strategies.ProvisionBootstrapStrategy = (*BootstrapProvisioner)(nil)

func New(repository capabilityrepo.Repository) strategies.ProvisionBootstrapStrategy {
	return &BootstrapProvisioner{repository: repository}
}

func (strategy *BootstrapProvisioner) Validate(ctx context.Context, _ *flows.ProvisionBootstrap) corepipeline.Outcome[struct{}] {
	if coreutils.IsNull(ctx) || ctx.Err() != nil || coreutils.IsNull(strategy) || coreutils.IsNull(strategy.repository) {
		return corepipeline.Fail[struct{}](capabilityservice.ErrInvalidRegistration)
	}
	return corepipeline.Next[struct{}]()
}

func (strategy *BootstrapProvisioner) Prepare(_ context.Context, state *flows.ProvisionBootstrap) corepipeline.Outcome[struct{}] {
	values := make([]capabilityrepo.Registration, 0, len(state.Definitions))
	seen := make(map[string]struct{}, len(state.Definitions))
	for _, definition := range state.Definitions {
		if strings.HasPrefix(definition.Code, constants.RegistryCapabilityNamespacePrefix) {
			continue
		}
		level := scope.Level(definition.Scope)
		if !helpers.ValidCode(definition.Code) || (level != scope.Platform && level != scope.Project && level != scope.Tenant) {
			return corepipeline.Fail[struct{}](capabilityservice.ErrInvalidRegistration)
		}
		if _, exists := seen[definition.Code]; exists {
			return corepipeline.Fail[struct{}](capabilityservice.ErrInvalidRegistration)
		}
		seen[definition.Code] = struct{}{}
		values = append(values, capabilityrepo.Registration{Code: definition.Code, Scope: level})
	}
	state.Values = values
	return corepipeline.Next[struct{}]()
}

func (strategy *BootstrapProvisioner) Persist(ctx context.Context, state *flows.ProvisionBootstrap) corepipeline.Outcome[struct{}] {
	if len(state.Values) == 0 {
		return corepipeline.Return(struct{}{}, false)
	}
	if _, err := strategy.repository.RegisterBootstrap(ctx, state.Values); err != nil {
		return corepipeline.Fail[struct{}](err)
	}
	return corepipeline.Return(struct{}{}, false)
}
