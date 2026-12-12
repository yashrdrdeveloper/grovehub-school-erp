package impl

import (
	"context"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	"slices"
	"time"

	"grovehub/libs/core/utils"
	constants "grovehub/services/identity/internal/app/constants/authentication"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"

	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountrole"
	"grovehub/services/identity/internal/app/repository/invitation"
	"grovehub/services/identity/internal/app/services/approvalpolicy"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	"grovehub/services/identity/internal/app/services/authorization/operations/delegation"
	"grovehub/services/identity/internal/app/services/registration/operations/resend"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type Normalized struct {
	locker      authority.Locker
	readiness   approvalpolicy.Readiness
	authorizer  authorization.Service
	assignments accountrole.Repository
	sender      resend.ApprovedSender
	cooldown    invitation.CooldownReader
}

var _ resend.Operation = (*Normalized)(nil)

func NewNormalized(locker authority.Locker, readiness approvalpolicy.Readiness, authorizer authorization.Service, assignments accountrole.Repository, sender resend.ApprovedSender, cooldown invitation.CooldownReader) resend.Operation {
	return &Normalized{locker: locker, readiness: readiness, authorizer: authorizer, assignments: assignments, sender: sender, cooldown: cooldown}
}

func (operation *Normalized) Execute(ctx context.Context, accountID string) error {
	if utils.IsNull(ctx) {
		return principal.ErrAuthenticationRequired
	}
	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return err
	}
	if utils.IsNull(operation) || utils.IsNull(operation.locker) || utils.IsNull(operation.readiness) || utils.IsNull(operation.authorizer) || utils.IsNull(operation.assignments) || utils.IsNull(operation.sender) || utils.IsNull(operation.cooldown) {
		return authorization.ErrUnavailable
	}
	return operation.locker.Run(ctx, actor.TenantID, func(tx context.Context) error {
		effective, err := operation.authorizer.Effective(tx)
		if err != nil {
			return err
		}
		if !slices.Contains(effective, authconstants.AccountResendInvitation) {
			return authorization.ErrForbidden
		}
		if err := operation.readiness.Require(tx, actor.TenantID); err != nil {
			return err
		}
		assignment, err := operation.assignments.Find(tx, actor.TenantID, accountID)
		if err != nil {
			return err
		}
		if utils.IsNotEqual(assignment.Status, domainconstants.PendingSetup) || utils.IsEmpty(assignment.PrimaryRoleID) {
			return accountrepo.ErrConflict
		}
		ids := append([]string{assignment.PrimaryRoleID}, assignment.SecondaryRoleIDs...)
		candidates, err := operation.assignments.Candidates(tx, actor.TenantID, ids)
		if err != nil {
			return err
		}
		for _, candidate := range candidates {
			for _, code := range candidate.Codes {
				if !delegation.HoldsEffective(effective, code) {
					return authorization.ErrForbidden
				}
			}
			if utils.IsNotEqual(candidate.Status, domainconstants.RoleActive) || utils.IsEmpty(candidate.Codes) {
				return accountrole.ErrIneligible
			}
		}
		recent, err := operation.cooldown.RecentSetup(tx, assignment.AccountID, time.Now().UTC().Add(-constants.ResendCooldown))
		if err != nil {
			return err
		}
		if recent {
			return accountrepo.ErrConflict
		}
		return operation.sender.Queue(tx, actor.TenantID, assignment)
	})
}
