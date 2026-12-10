package helpers

import (
	"context"
	"strings"

	coreid "grovehub/libs/core/id"
	"grovehub/services/identity/internal/app/constants/domain"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/repository/rolepersona"
	"grovehub/services/identity/internal/app/services/projectcatalog/constants"
)

// CreateDelegationRole coordinates writes owned by Role and RolePersona.
func CreateDelegationRole(ctx context.Context, tenantID string, roles role.ProvisioningRepository, personas rolepersona.Repository) (string, error) {
	roleID, err := coreid.NewUUIDv7()
	if err != nil {
		return "", err
	}
	name := constants.DelegationRoleNamePrefix + roleID
	normalizedName := strings.ToLower(name)
	if err := roles.CreateProvisioningRole(ctx, entity.Role{RoleID: roleID, TenantID: tenantID, Name: name, NormalizedName: normalizedName, Description: constants.DelegationRoleDescription, Status: domain.RoleActive, SearchDetails: normalizedName}); err != nil {
		return "", err
	}
	if err := personas.Create(ctx, entity.RolePersona{TenantID: tenantID, RoleID: roleID, PersonaCode: constants.DelegationRolePersona}); err != nil {
		return "", err
	}
	return roleID, nil
}
