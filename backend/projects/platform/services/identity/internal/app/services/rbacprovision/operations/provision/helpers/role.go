package helpers

import (
	"context"
	"encoding/json"
	"errors"

	coreid "grovehub/libs/core/id"
	"grovehub/libs/core/utils"
	domain "grovehub/services/identity/internal/app/constants/domain"
	"grovehub/services/identity/internal/app/entity"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	accountrolerepo "grovehub/services/identity/internal/app/repository/accountrole"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	rolepermissionrepo "grovehub/services/identity/internal/app/repository/rolepermission"
	rolepersonarepo "grovehub/services/identity/internal/app/repository/rolepersona"
	receiptrepo "grovehub/services/identity/internal/app/repository/tenantrbacprovisionreceipt"
	"grovehub/services/identity/internal/app/services/rbacprovision"
)

const (
	tenantAdministratorRoleName = "Tenant administrator"
	tenantAdministratorPersona  = "TENANT_ADMINISTRATOR"
)

func CreateRole(ctx context.Context, m rbacprovision.Manifest, operator string, ids []string, roles rolerepo.ProvisioningRepository, personas rolepersonarepo.Repository, grants rolepermissionrepo.ProvisioningRepository) (string, error) {
	roleID, err := coreid.NewUUIDv7()
	if err != nil {
		return "", err
	}
	actor := utils.OptionalString(operator)
	if err := roles.CreateProvisioningRole(ctx, entity.Role{RoleID: roleID, TenantID: m.TenantID, Name: tenantAdministratorRoleName, NormalizedName: "tenant administrator", Status: domain.RoleActive, SearchDetails: "tenant administrator", CreatedBy: actor, UpdatedBy: actor}); err != nil {
		return "", err
	}
	if err := personas.Create(ctx, entity.RolePersona{TenantID: m.TenantID, RoleID: roleID, PersonaCode: tenantAdministratorPersona}); err != nil {
		return "", err
	}
	for _, id := range ids {
		if err := grants.Create(ctx, entity.RolePermission{TenantID: m.TenantID, RoleID: roleID, PermissionID: id, GrantedBy: actor}); err != nil {
			return "", err
		}
	}
	return roleID, nil
}

func AssignAdministrators(ctx context.Context, m rbacprovision.Manifest, operator, roleID string, assignments accountrolerepo.ProvisioningRepository, accounts accountrepo.VersionWriter) error {
	actor := utils.OptionalString(operator)
	for _, administrator := range m.Administrators {
		if err := assignments.CreatePrimary(ctx, entity.AccountRole{TenantID: m.TenantID, AccountID: administrator.AccountID, RoleID: roleID, GrantedBy: actor}); err != nil {
			return err
		}
		if err := accounts.AdvanceRoleAssignmentVersion(ctx, m.TenantID, administrator.AccountID, administrator.Version); err != nil {
			if errors.Is(err, accountrepo.ErrVersionConflict) {
				return rbacprovision.ErrConflict
			}
			return err
		}
	}
	return nil
}

func WriteReceipt(ctx context.Context, m rbacprovision.Manifest, operator, digest, roleID string, permissionCount int, receipts receiptrepo.Repository) (rbacprovision.Result, error) {
	receiptID, err := coreid.NewUUIDv7()
	if err != nil {
		return rbacprovision.Result{}, err
	}
	result := rbacprovision.Result{ReceiptID: receiptID, RoleID: roleID, Administrators: len(m.Administrators), Permissions: permissionCount}
	payload, err := json.Marshal(result)
	if err != nil {
		return rbacprovision.Result{}, err
	}
	if err := receipts.Create(ctx, entity.TenantRBACProvisionReceipt{ReceiptID: receiptID, TenantID: m.TenantID, OperatorID: operator, InputSHA256: digest, Result: payload}); err != nil {
		return rbacprovision.Result{}, err
	}
	return result, nil
}
