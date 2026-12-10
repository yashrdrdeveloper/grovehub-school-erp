package helpers

import (
	"context"
	"errors"

	"grovehub/libs/platform/scope"
	"grovehub/services/identity/client/projectcatalog"
	"grovehub/services/identity/internal/app/entity"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	accountrolerepo "grovehub/services/identity/internal/app/repository/accountrole"
	projectreceipt "grovehub/services/identity/internal/app/repository/projectpermissionprovisionreceipt"
	rolepermissionrepo "grovehub/services/identity/internal/app/repository/rolepermission"
)

// RecordFirstGrants coordinates receipt and RolePermission persistence under the tenant lock.
func RecordFirstGrants(ctx context.Context, request projectcatalog.ProvisionRequest, projectID, roleID string, execution scope.Execution, generation int64, ids []string, receipts projectreceipt.Repository, grants rolepermissionrepo.ProvisioningRepository) error {
	for _, id := range ids {
		created, err := receipts.Create(ctx, entity.ProjectPermissionProvisionReceipt{TenantID: request.TenantID, ProjectID: projectID, PermissionID: id, AccountID: request.AccountID, RoleID: roleID, WorkloadID: execution.WorkloadID, AccountVersion: request.AccountVersion, TenantGeneration: generation})
		if err != nil {
			return err
		}
		if !created {
			return projectcatalog.ErrConflict
		}
		if err := grants.Create(ctx, entity.RolePermission{TenantID: request.TenantID, RoleID: roleID, PermissionID: id}); err != nil {
			return err
		}
	}
	return nil
}

// AssignDelegationRole coordinates AccountRole and Account writes in one transaction.
func AssignDelegationRole(ctx context.Context, request projectcatalog.ProvisionRequest, roleID string, assignments accountrolerepo.ProvisioningRepository, accounts accountrepo.VersionWriter) error {
	if err := assignments.CreateSecondary(ctx, entity.AccountRole{TenantID: request.TenantID, AccountID: request.AccountID, RoleID: roleID}); err != nil {
		return err
	}
	if err := accounts.AdvanceRoleAssignmentVersion(ctx, request.TenantID, request.AccountID, request.AccountVersion); err != nil {
		if errors.Is(err, accountrepo.ErrVersionConflict) {
			return projectcatalog.ErrConflict
		}
		return err
	}
	return nil
}
