package impl

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/google/uuid"

	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/scope"
	registrycapability "grovehub/services/registry/internal/app/constants/authorization"
	dto "grovehub/services/registry/internal/app/dto/capability"
	"grovehub/services/registry/internal/app/entity"
	"grovehub/services/registry/internal/app/repository/capability"
	capabilityservice "grovehub/services/registry/internal/app/services/capability"
	capabilityconstants "grovehub/services/registry/internal/app/services/capability/constants"
)

var (
	ErrInvalidRegistration = errors.New(capabilityconstants.InvalidCapabilityRegistrationMessage)
	ErrRegistrationDenied  = errors.New(capabilityconstants.CapabilityRegistrationDeniedMessage)
	validCode              = regexp.MustCompile(capabilityconstants.CapabilityCodePattern)
)

type Service struct{ repository capability.Repository }

var _ capabilityservice.Service = (*Service)(nil)

func New(repository capability.Repository) capabilityservice.Service {
	return &Service{repository: repository}
}

func (s *Service) Register(ctx context.Context, input dto.RegisterInput) (int, error) {
	if s == nil || s.repository == nil || ctx == nil || ctx.Err() != nil || len(input.Capabilities) == 0 || len(input.Capabilities) > capabilityconstants.MaximumRegisteredCapabilities {
		return 0, ErrInvalidRegistration
	}
	execution, err := scope.Require(ctx, scope.Target{Level: scope.Platform}, registrycapability.CapabilityRegister)
	if err != nil || execution.PrincipalType != scope.Workload || !validUUID(execution.WorkloadID) {
		return 0, ErrRegistrationDenied
	}

	values := make([]entity.Capability, 0, len(input.Capabilities))
	seen := make(map[string]struct{}, len(input.Capabilities))
	for _, definition := range input.Capabilities {
		code := definition.Code
		if !validCode.MatchString(code) || strings.HasPrefix(code, capabilityconstants.RegistryCapabilityNamespacePrefix) ||
			(definition.Scope != scope.Platform && definition.Scope != scope.Project && definition.Scope != scope.Tenant) {
			return 0, ErrInvalidRegistration
		}
		key := code + capabilityconstants.CapabilityScopeKeySeparator + string(definition.Scope)
		if _, exists := seen[key]; exists {
			return 0, ErrInvalidRegistration
		}
		seen[key] = struct{}{}
		values = append(values, entity.Capability{
			Code: code, Scope: definition.Scope, RegisteredByWorkload: execution.WorkloadID,
		})
	}
	return s.repository.Register(ctx, values)
}

func (s *Service) ProvisionBootstrap(ctx context.Context, definitions []platformbootstrap.CapabilityDefinition) error {
	if s == nil || s.repository == nil || ctx == nil || ctx.Err() != nil {
		return ErrInvalidRegistration
	}
	values := make([]entity.Capability, 0, len(definitions))
	seen := make(map[string]struct{}, len(definitions))
	for _, definition := range definitions {
		if strings.HasPrefix(definition.Code, capabilityconstants.RegistryCapabilityNamespacePrefix) {
			continue
		}
		level := scope.Level(definition.Scope)
		if !validCode.MatchString(definition.Code) || level != scope.Platform && level != scope.Project && level != scope.Tenant {
			return ErrInvalidRegistration
		}
		if _, exists := seen[definition.Code]; exists {
			return ErrInvalidRegistration
		}
		seen[definition.Code] = struct{}{}
		values = append(values, entity.Capability{Code: definition.Code, Scope: level})
	}
	if len(values) == 0 {
		return nil
	}
	_, err := s.repository.RegisterBootstrap(ctx, values)
	return err
}

func validUUID(value string) bool {
	parsed, err := uuid.Parse(value)
	return err == nil && parsed != uuid.Nil && parsed.String() == value
}
