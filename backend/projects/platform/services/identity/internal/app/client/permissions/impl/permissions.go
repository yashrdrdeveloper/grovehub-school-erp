package impl

import (
	"context"
	"errors"

	"grovehub/services/identity/client/permissions"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	identityauthorization "grovehub/services/identity/internal/app/services/authorization"
	registryservice "grovehub/services/identity/internal/app/services/registry"
)

var (
	ErrInvalidCheck        = errors.New("invalid permission check")
	ErrInvalidRegistration = errors.New("invalid permission registration")
)

type client struct {
	authorizer identityauthorization.Service
	registry   registryservice.Service
}

var _ permissions.Client = (*client)(nil)
var _ permissions.Registrar = (*client)(nil)

func New(authorizer identityauthorization.Service, registry registryservice.Service) *client {
	return &client{authorizer: authorizer, registry: registry}
}

func (c *client) Check(ctx context.Context, request permissions.CheckRequest) (permissions.CheckResponse, error) {
	if c == nil || c.authorizer == nil || ctx == nil || ctx.Err() != nil || len(request.Permissions) == 0 || len(request.Permissions) > 100 {
		return permissions.CheckResponse{}, ErrInvalidCheck
	}
	response := permissions.CheckResponse{Permissions: make([]permissions.Decision, 0, len(request.Permissions))}
	for _, rawCode := range request.Permissions {
		decision := permissions.Decision{Code: rawCode}
		if rawCode != "" {
			err := c.authorizer.Require(ctx, authconstants.PermissionCode(rawCode))
			switch {
			case err == nil:
				decision.Allowed = true
			case errors.Is(err, identityauthorization.ErrForbidden):
				decision.Allowed = false
			default:
				return permissions.CheckResponse{}, err
			}
		}
		response.Permissions = append(response.Permissions, decision)
	}
	return response, nil
}

func (c *client) Register(ctx context.Context, request permissions.Registration) (permissions.RegistrationResult, error) {
	if c == nil || c.registry == nil || ctx == nil || ctx.Err() != nil ||
		len(request.Features)+len(request.Permissions) == 0 || len(request.Features)+len(request.Permissions) > 100 {
		return permissions.RegistrationResult{}, ErrInvalidRegistration
	}
	definitions := registryservice.Request{Module: request.Module}
	for _, feature := range request.Features {
		definitions.FeatureDefinitions = append(definitions.FeatureDefinitions, authconstants.FeatureDefinition{
			Module: request.Module, Code: authconstants.FeatureCode(feature.Code), Name: feature.Name,
		})
	}
	for _, permission := range request.Permissions {
		definitions.PermissionDefinitions = append(definitions.PermissionDefinitions, authconstants.PermissionDefinition{
			Module: request.Module, Code: authconstants.PermissionCode(permission.Code), Name: permission.Name,
			Feature: authconstants.FeatureCode(permission.Feature), Delegation: authconstants.DelegationScope(permission.Delegation),
		})
	}
	result, err := c.registry.Register(ctx, definitions)
	if err != nil {
		return permissions.RegistrationResult{}, err
	}
	return permissions.RegistrationResult{FeaturesCreated: result.FeaturesCreated, PermissionsCreated: result.PermissionsCreated}, nil
}
