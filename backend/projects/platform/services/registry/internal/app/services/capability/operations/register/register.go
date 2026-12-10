package register

import (
	"context"
	coreutils "grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	registrycapability "grovehub/services/registry/internal/app/constants/authorization"
	dto "grovehub/services/registry/internal/app/dto/capability"
	capabilityrepo "grovehub/services/registry/internal/app/repository/capability"
	capabilityservice "grovehub/services/registry/internal/app/services/capability"
	"grovehub/services/registry/internal/app/services/capability/constants"
	"grovehub/services/registry/internal/app/services/capability/helpers"
	"strings"
)

type RegisterOperation struct{ repository capabilityrepo.Repository }

func New(repo capabilityrepo.Repository) *RegisterOperation {
	return &RegisterOperation{repository: repo}
}

func (operation *RegisterOperation) Register(ctx context.Context, input dto.RegisterInput) (int, error) {
	if operation == nil || coreutils.IsNull(operation.repository) || coreutils.IsNull(ctx) || ctx.Err() != nil || len(input.Capabilities) == 0 || len(input.Capabilities) > constants.MaximumRegisteredCapabilities {
		return 0, capabilityservice.ErrInvalidRegistration
	}
	execution, err := scope.Require(ctx, scope.Target{Level: scope.Platform}, registrycapability.CapabilityRegister)
	if err != nil || execution.PrincipalType != scope.Workload || !helpers.ValidWorkloadID(execution.WorkloadID) {
		return 0, capabilityservice.ErrRegistrationDenied
	}
	values := make([]capabilityrepo.Registration, 0, len(input.Capabilities))
	seen := make(map[string]struct{}, len(input.Capabilities))
	for _, definition := range input.Capabilities {
		code := definition.Code
		if !helpers.ValidCode(code) || strings.HasPrefix(code, constants.RegistryCapabilityNamespacePrefix) || (definition.Scope != scope.Platform && definition.Scope != scope.Project && definition.Scope != scope.Tenant) {
			return 0, capabilityservice.ErrInvalidRegistration
		}
		key := code + constants.CapabilityScopeKeySeparator + string(definition.Scope)
		if _, exists := seen[key]; exists {
			return 0, capabilityservice.ErrInvalidRegistration
		}
		seen[key] = struct{}{}
		values = append(values, capabilityrepo.Registration{Code: code, Scope: definition.Scope, RegisteredByWorkload: execution.WorkloadID})
	}
	return operation.repository.Register(ctx, values)
}
