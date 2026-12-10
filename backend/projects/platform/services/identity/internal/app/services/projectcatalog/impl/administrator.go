package impl

import (
	"context"
	"errors"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/services/identity/client/projectcatalog"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	authhelpers "grovehub/services/identity/internal/app/helpers/authorization"
	"grovehub/services/identity/internal/app/services/authorization/operations/evaluate"
	"grovehub/services/identity/internal/app/services/authorization/readmodel"
	accountroleconstants "grovehub/services/identity/internal/app/validators/accountrole/constants"
)

func (r *provisioner) checkAdministrator(ctx context.Context, request projectcatalog.ProvisionRequest) error {
	version, err := r.accountLocks.LockProvisioningAccount(ctx, request.TenantID, request.AccountID)
	if err != nil {
		return scope.ErrDenied
	}
	if utils.IsNotEqual(version, request.AccountVersion) {
		return projectcatalog.ErrConflict
	}
	snapshot, err := r.authorization.LoadSnapshot(ctx, request.TenantID, request.AccountID)
	if errors.Is(err, authorization.ErrNotFound) {
		return scope.ErrDenied
	}
	if err != nil {
		return err
	}
	for _, code := range authhelpers.AdministratorRecoveryCapabilities() {
		if !evaluate.AllowedFor(request.AccountID, request.TenantID, code, snapshot) {
			return scope.ErrDenied
		}
	}
	counts, err := r.assignmentReader.CountForAccount(ctx, request.TenantID, request.AccountID)
	if err != nil {
		return err
	}
	if utils.IsNotEqual(counts.Primary, int64(1)) || counts.Secondary >= int64(accountroleconstants.MaxSecondaryRoles) {
		return projectcatalog.ErrConflict
	}
	return nil
}

// verifyDelegation checks the resulting effective permissions before commit.
func (r *provisioner) verifyDelegation(ctx context.Context, request projectcatalog.ProvisionRequest, codes []authconstants.PermissionCode) error {
	after, err := r.authorization.LoadSnapshot(ctx, request.TenantID, request.AccountID)
	if err != nil {
		return err
	}
	for _, code := range append(authhelpers.AdministratorRecoveryCapabilities(), codes...) {
		if !evaluate.AllowedFor(request.AccountID, request.TenantID, code, after) {
			return scope.ErrDenied
		}
	}
	return nil
}
