package impl

import (
	"context"
	coreerrors "grovehub/libs/core/errors"
	"grovehub/services/audit/internal/app/accessor/identity"
	"grovehub/services/audit/internal/app/bootstrap/constants"
	authorizationconstants "grovehub/services/audit/internal/app/constants/authorization"
)

func registerPermissions(ctx context.Context, identityAccessor identity.Accessor) error {
	registrationCtx, cancel := context.WithTimeout(ctx, constants.PermissionRegistrationTimeout)
	defer cancel()
	if _, err := identityAccessor.Register(registrationCtx, identity.Registration{
		Module:   authorizationconstants.Module,
		Features: []identity.FeatureDefinition{{Code: authorizationconstants.ActivityManagement, Name: authorizationconstants.ActivityManagementName}},
		Permissions: []identity.PermissionDefinition{{
			Code: authorizationconstants.ActivityView, Name: authorizationconstants.ActivityViewName,
			Feature: authorizationconstants.ActivityManagement, Delegation: "TENANT_DELEGABLE",
		}},
	}); err != nil {
		return coreerrors.Wrap(constants.DependenciesRequired, err)
	}

	return nil
}
