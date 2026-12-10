package impl

import (
	"context"
	corepipeline "grovehub/libs/core/pipeline"
	coreutils "grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	registrycapability "grovehub/services/registry/internal/app/constants/authorization"
	capabilityrepo "grovehub/services/registry/internal/app/repository/capability"
	capabilityservice "grovehub/services/registry/internal/app/services/capability"
	"grovehub/services/registry/internal/app/services/capability/constants"
	"grovehub/services/registry/internal/app/services/capability/helpers"
	"grovehub/services/registry/internal/app/services/capability/operations/register/flows"
	"grovehub/services/registry/internal/app/services/capability/operations/register/strategies"
	"strings"
)

type Registrar struct{ repository capabilityrepo.Repository }

var _ strategies.RegisterStrategy = (*Registrar)(nil)

func New(repository capabilityrepo.Repository) strategies.RegisterStrategy {
	return &Registrar{repository: repository}
}

func (strategy *Registrar) ValidateRequest(ctx context.Context, state *flows.Register) corepipeline.Outcome[int] {
	if coreutils.IsNull(ctx) || ctx.Err() != nil || coreutils.IsNull(strategy) || coreutils.IsNull(strategy.repository) || len(state.Input.Capabilities) == 0 || len(state.Input.Capabilities) > constants.MaximumRegisteredCapabilities {
		return corepipeline.Fail[int](capabilityservice.ErrInvalidRegistration)
	}
	return corepipeline.Next[int]()
}

func (strategy *Registrar) Authorize(ctx context.Context, state *flows.Register) corepipeline.Outcome[int] {
	execution, err := scope.Require(ctx, scope.Target{Level: scope.Platform}, registrycapability.CapabilityRegister)
	if err != nil || execution.PrincipalType != scope.Workload || !helpers.ValidWorkloadID(execution.WorkloadID) {
		return corepipeline.Fail[int](capabilityservice.ErrRegistrationDenied)
	}
	state.WorkloadID = execution.WorkloadID
	return corepipeline.Next[int]()
}

func (strategy *Registrar) ValidateDefinitions(_ context.Context, state *flows.Register) corepipeline.Outcome[int] {
	values := make([]capabilityrepo.Registration, 0, len(state.Input.Capabilities))
	seen := make(map[string]struct{}, len(state.Input.Capabilities))
	for _, definition := range state.Input.Capabilities {
		code := definition.Code
		if !helpers.ValidCode(code) || strings.HasPrefix(code, constants.RegistryCapabilityNamespacePrefix) || (definition.Scope != scope.Platform && definition.Scope != scope.Project && definition.Scope != scope.Tenant) {
			return corepipeline.Fail[int](capabilityservice.ErrInvalidRegistration)
		}
		key := code + constants.CapabilityScopeKeySeparator + string(definition.Scope)
		if _, exists := seen[key]; exists {
			return corepipeline.Fail[int](capabilityservice.ErrInvalidRegistration)
		}
		seen[key] = struct{}{}
		values = append(values, capabilityrepo.Registration{Code: code, Scope: definition.Scope, RegisteredByWorkload: state.WorkloadID})
	}
	state.Values = values
	return corepipeline.Next[int]()
}

func (strategy *Registrar) Persist(ctx context.Context, state *flows.Register) corepipeline.Outcome[int] {
	count, err := strategy.repository.Register(ctx, state.Values)
	if err != nil {
		return corepipeline.Fail[int](err)
	}
	return corepipeline.Return(count, false)
}
