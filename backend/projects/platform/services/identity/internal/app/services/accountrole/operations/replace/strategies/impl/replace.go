package impl

import (
	"context"
	"errors"
	"slices"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	authhelpers "grovehub/services/identity/internal/app/helpers/authorization"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountrole"
	permissionrepo "grovehub/services/identity/internal/app/repository/permission"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/services/accountrole/helpers"
	"grovehub/services/identity/internal/app/services/accountrole/operations/replace/flows"
	"grovehub/services/identity/internal/app/services/accountrole/operations/replace/strategies"
	rolehelpers "grovehub/services/identity/internal/app/services/role/helpers"
)

type Replacer struct {
	reads       accountrole.Repository
	accountLock accountrepo.AssignmentLocker
	roleLock    rolerepo.CandidateLocker
	writer      accountrole.AssignmentWriter
	accounts    accountrepo.VersionWriter
	permissions permissionrepo.TenantCatalogReader
}

var _ strategies.ReplaceStrategy = (*Replacer)(nil)

func New(reads accountrole.Repository, accountLock accountrepo.AssignmentLocker, roleLock rolerepo.CandidateLocker, writer accountrole.AssignmentWriter, accounts accountrepo.VersionWriter, permissions permissionrepo.TenantCatalogReader) strategies.ReplaceStrategy {
	return &Replacer{reads: reads, accountLock: accountLock, roleLock: roleLock, writer: writer, accounts: accounts, permissions: permissions}
}

func (strategy *Replacer) Ready() bool {
	return !utils.IsNull(strategy) && !utils.IsNull(strategy.reads) && !utils.IsNull(strategy.accountLock) && !utils.IsNull(strategy.roleLock) && !utils.IsNull(strategy.writer) && !utils.IsNull(strategy.accounts) && !utils.IsNull(strategy.permissions)
}

func (strategy *Replacer) LockAccount(ctx context.Context, state *flows.Replace) corepipeline.Outcome[accountrole.Assignment] {
	if err := strategy.accountLock.LockForRoleAssignment(ctx, state.Request.TenantID, state.Request.AccountID); err != nil {
		return corepipeline.Fail[accountrole.Assignment](err)
	}
	return corepipeline.Next[accountrole.Assignment]()
}

func (strategy *Replacer) LoadCurrent(ctx context.Context, state *flows.Replace) corepipeline.Outcome[accountrole.Assignment] {
	current, err := strategy.reads.Find(ctx, state.Request.TenantID, state.Request.AccountID)
	if err != nil {
		return corepipeline.Fail[accountrole.Assignment](err)
	}
	state.Current = current
	return corepipeline.Next[accountrole.Assignment]()
}

func (strategy *Replacer) LockCandidates(ctx context.Context, state *flows.Replace) corepipeline.Outcome[accountrole.Assignment] {
	state.RoleIDs = helpers.RoleIDs(state.Current, state.Request)
	if err := strategy.roleLock.LockCandidates(ctx, state.Request.TenantID, state.RoleIDs); err != nil {
		return corepipeline.Fail[accountrole.Assignment](err)
	}
	return corepipeline.Next[accountrole.Assignment]()
}

func (strategy *Replacer) LoadCandidates(ctx context.Context, state *flows.Replace) corepipeline.Outcome[accountrole.Assignment] {
	candidates, err := strategy.reads.Candidates(ctx, state.Request.TenantID, state.RoleIDs)
	if err != nil {
		return corepipeline.Fail[accountrole.Assignment](err)
	}
	state.Candidates = candidates
	return corepipeline.Next[accountrole.Assignment]()
}

func (*Replacer) ValidateCandidates(_ context.Context, state *flows.Replace) corepipeline.Outcome[accountrole.Assignment] {
	if err := helpers.ValidateCandidates(state.Current, state.Request, state.Candidates); err != nil {
		return corepipeline.Fail[accountrole.Assignment](err)
	}
	return corepipeline.Next[accountrole.Assignment]()
}

func (strategy *Replacer) ValidateDelegation(ctx context.Context, state *flows.Replace) corepipeline.Outcome[accountrole.Assignment] {
	for _, candidate := range state.Candidates {
		if !helpers.ProposedRole(state.Request, candidate.RoleID) {
			continue
		}
		if _, valid := authhelpers.DelegationSet(candidate.Codes); !valid {
			return corepipeline.Fail[accountrole.Assignment](accountrole.ErrInvalidAssignment)
		}
		dynamic := make([]authconstants.PermissionCode, 0)
		for _, code := range candidate.Codes {
			if !authhelpers.CanDelegateToTenant(code) {
				dynamic = append(dynamic, code)
			}
		}
		if len(dynamic) > 0 {
			if _, err := rolehelpers.ResolveTenantPermissionIDs(ctx, state.Request.TenantID, dynamic, strategy.permissions); err != nil {
				return corepipeline.Fail[accountrole.Assignment](err)
			}
		}
	}
	return corepipeline.Next[accountrole.Assignment]()
}

func (*Replacer) DetectNoChange(_ context.Context, state *flows.Replace) corepipeline.Outcome[accountrole.Assignment] {
	state.NoChange = utils.IsEqual(state.Current.PrimaryRoleID, state.Request.PrimaryRoleID) && slices.Equal(state.Current.SecondaryRoleIDs, state.Request.SecondaryRoleIDs)
	return corepipeline.Next[accountrole.Assignment]()
}

func (strategy *Replacer) Persist(ctx context.Context, state *flows.Replace) corepipeline.Outcome[accountrole.Assignment] {
	if state.NoChange {
		state.Result = state.Current
		return corepipeline.Next[accountrole.Assignment]()
	}
	if err := strategy.writer.ReplaceAssignments(ctx, state.Request.TenantID, state.Request.AccountID, state.Request.ActorID, state.Request.PrimaryRoleID, state.Request.SecondaryRoleIDs); err != nil {
		return corepipeline.Fail[accountrole.Assignment](err)
	}
	if err := strategy.accounts.AdvanceRoleAssignmentVersion(ctx, state.Request.TenantID, state.Request.AccountID, state.Request.Version); err != nil {
		if errors.Is(err, accountrepo.ErrVersionConflict) {
			return corepipeline.Fail[accountrole.Assignment](accountrole.ErrVersionConflict)
		}
		return corepipeline.Fail[accountrole.Assignment](err)
	}
	return corepipeline.Next[accountrole.Assignment]()
}

func (strategy *Replacer) Refresh(ctx context.Context, state *flows.Replace) corepipeline.Outcome[accountrole.Assignment] {
	if state.NoChange {
		return corepipeline.Return(state.Result, false)
	}
	assignment, err := strategy.reads.Find(ctx, state.Request.TenantID, state.Request.AccountID)
	if err != nil {
		return corepipeline.Fail[accountrole.Assignment](err)
	}
	return corepipeline.Return(assignment, false)
}
