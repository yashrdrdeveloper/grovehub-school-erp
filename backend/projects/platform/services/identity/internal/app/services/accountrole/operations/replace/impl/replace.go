package impl

import (
	"context"
	"errors"
	"slices"

	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	authhelpers "grovehub/services/identity/internal/app/helpers/authorization"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountrole"
	permissionrepo "grovehub/services/identity/internal/app/repository/permission"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/services/accountrole/helpers"
	"grovehub/services/identity/internal/app/services/accountrole/operations/replace"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	rolehelpers "grovehub/services/identity/internal/app/services/role/helpers"
)

type Operation struct {
	guard       authority.Guard
	reads       accountrole.Repository
	accountLock accountrepo.AssignmentLocker
	roleLock    rolerepo.CandidateLocker
	writer      accountrole.AssignmentWriter
	accounts    accountrepo.VersionWriter
	permissions permissionrepo.TenantCatalogReader
}

var _ replace.Operation = (*Operation)(nil)

func New(guard authority.Guard, reads accountrole.Repository, accountLock accountrepo.AssignmentLocker, roleLock rolerepo.CandidateLocker, writer accountrole.AssignmentWriter, accounts accountrepo.VersionWriter, permissions permissionrepo.TenantCatalogReader) replace.Operation {
	return &Operation{guard: guard, reads: reads, accountLock: accountLock, roleLock: roleLock, writer: writer, accounts: accounts, permissions: permissions}
}

func (operation *Operation) Execute(ctx context.Context, request accountrole.Replacement) (accountrole.Assignment, error) {
	request, err := helpers.NormalizeReplacement(request)
	if err != nil {
		return accountrole.Assignment{}, err
	}
	if utils.IsNull(ctx) || utils.IsNull(operation) || utils.IsNull(operation.guard) || utils.IsNull(operation.reads) || utils.IsNull(operation.accountLock) || utils.IsNull(operation.roleLock) || utils.IsNull(operation.writer) || utils.IsNull(operation.accounts) || utils.IsNull(operation.permissions) {
		return accountrole.Assignment{}, authorization.ErrUnavailable
	}
	var assignment accountrole.Assignment
	err = operation.guard.Run(ctx, request.TenantID, func(tx context.Context) error {
		if err := operation.accountLock.LockForRoleAssignment(tx, request.TenantID, request.AccountID); err != nil {
			return err
		}
		current, err := operation.reads.Find(tx, request.TenantID, request.AccountID)
		if err != nil {
			return err
		}
		ids := helpers.RoleIDs(current, request)
		if err := operation.roleLock.LockCandidates(tx, request.TenantID, ids); err != nil {
			return err
		}
		candidates, err := operation.reads.Candidates(tx, request.TenantID, ids)
		if err != nil {
			return err
		}
		if err := helpers.ValidateCandidates(current, request, candidates); err != nil {
			return err
		}
		for _, candidate := range candidates {
			if !helpers.ProposedRole(request, candidate.RoleID) {
				continue
			}
			if _, valid := authhelpers.DelegationSet(candidate.Codes); !valid {
				return accountrole.ErrInvalidAssignment
			}
			dynamic := make([]authconstants.PermissionCode, 0)
			for _, code := range candidate.Codes {
				if !authhelpers.CanDelegateToTenant(code) {
					dynamic = append(dynamic, code)
				}
			}
			if len(dynamic) > 0 {
				if _, err := rolehelpers.ResolveTenantPermissionIDs(tx, request.TenantID, dynamic, operation.permissions); err != nil {
					return err
				}
			}
		}
		if utils.IsEqual(current.PrimaryRoleID, request.PrimaryRoleID) && slices.Equal(current.SecondaryRoleIDs, request.SecondaryRoleIDs) {
			assignment = current
			return nil
		}
		if err := operation.writer.ReplaceAssignments(tx, request.TenantID, request.AccountID, request.ActorID, request.PrimaryRoleID, request.SecondaryRoleIDs); err != nil {
			return err
		}
		if err := operation.accounts.AdvanceRoleAssignmentVersion(tx, request.TenantID, request.AccountID, request.Version); err != nil {
			if errors.Is(err, accountrepo.ErrVersionConflict) {
				return accountrole.ErrVersionConflict
			}
			return err
		}
		assignment, err = operation.reads.Find(tx, request.TenantID, request.AccountID)
		return err
	})
	if err != nil {
		return accountrole.Assignment{}, err
	}
	return assignment, nil
}
