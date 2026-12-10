package impl

import (
	"context"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	constants "grovehub/services/identity/internal/app/constants/authentication"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountrole"
	"grovehub/services/identity/internal/app/services/account/operations/setup/eligibility"
	authrepo "grovehub/services/identity/internal/app/services/authorization/readmodel"
	"grovehub/services/identity/internal/app/services/registration"
)

type Approved struct {
	accounts    accountrepo.Reader
	assignments accountrole.Repository
	snapshots   authrepo.Repository
	sender      registration.InvitationSender
}

func NewApproved(accounts accountrepo.Reader, assignments accountrole.Repository, snapshots authrepo.Repository, sender registration.InvitationSender) *Approved {
	return &Approved{accounts: accounts, assignments: assignments, snapshots: snapshots, sender: sender}
}

// Queue is invoked only by the approval executor after a successful assignment.
// It joins the same transaction; delivery remains asynchronous.
func (operation *Approved) Queue(ctx context.Context, tenantID string, assignment accountrole.Assignment) error {
	if utils.IsNotEqual(assignment.Status, domainconstants.PendingSetup) {
		return nil
	}
	if utils.IsNull(ctx) || utils.IsNull(operation) || !coredatabase.TransactionActive(ctx) || utils.IsNull(operation.accounts) || utils.IsNull(operation.sender) {
		return accountrole.ErrIneligible
	}
	account, err := operation.accounts.FindByID(ctx, assignment.AccountID)
	if err != nil {
		return err
	}
	if utils.IsNull(account.TenantID) || utils.IsNotEqual(*account.TenantID, tenantID) || utils.IsNotEqual(account.Version, assignment.Version) {
		return accountrole.ErrIneligible
	}
	if err := eligibility.Require(ctx, account, operation.assignments, operation.snapshots); err != nil {
		return err
	}
	return operation.sender.Queue(ctx, account, constants.AccountSetup, constants.RecipientDefault)
}
