package impl

import (
	"context"
	"errors"
	"time"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/session"
	integrationclient "grovehub/services/identity/internal/app/accessor/integration"
	constants "grovehub/services/identity/internal/app/constants/authentication"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountrole"
	"grovehub/services/identity/internal/app/repository/authority"
	authrepo "grovehub/services/identity/internal/app/repository/authorization"
	invitationrepo "grovehub/services/identity/internal/app/repository/invitation"
	tokenrepo "grovehub/services/identity/internal/app/repository/passwordtoken"
	invitationcontract "grovehub/services/identity/internal/app/services/registration/operations/invitation"
	mailhelpers "grovehub/services/identity/internal/app/services/registration/operations/invitation/helpers"
	"grovehub/services/identity/internal/app/services/registration/operations/invitation/internal/codec"
	codecimpl "grovehub/services/identity/internal/app/services/registration/operations/invitation/internal/codec/impl"
)

type Worker struct {
	repository  invitationrepo.Repository
	accounts    accountrepo.Reader
	tokens      tokenrepo.Repository
	locker      authority.Locker
	assignments accountrole.Repository
	snapshots   authrepo.Repository
	client      integrationclient.Client
	codec       codec.Codec
	tenantState session.TenantStateLookup
}

var _ invitationcontract.WorkerRunner = (*Worker)(nil)

func NewWorker(input invitationcontract.WorkerDependencies) invitationcontract.WorkerRunner {
	return &Worker{
		repository:  input.Repository,
		accounts:    input.Accounts,
		tokens:      input.Tokens,
		locker:      input.Locker,
		assignments: input.Assignments,
		snapshots:   input.Snapshots,
		client:      input.Client,
		codec:       codecimpl.New(input.Config.EncryptionKey),
		tenantState: input.TenantState,
	}
}

func (worker *Worker) RunOnce(ctx context.Context) (bool, error) {
	if utils.IsNull(ctx) || utils.IsNull(worker) || utils.IsNull(worker.codec) || utils.IsNull(worker.repository) || utils.IsNull(worker.accounts) || utils.IsNull(worker.tokens) || utils.IsNull(worker.locker) || utils.IsNull(worker.tenantState) {
		return false, invitationcontract.ErrWorkerUnavailable
	}
	ctx = session.WithTenantStateLookup(ctx, worker.tenantState)
	invitation, claimed, err := worker.repository.Claim(ctx, time.Now().UTC())
	if err != nil || !claimed {
		return claimed, err
	}
	data, err := worker.codec.Decrypt(invitation)
	if err != nil {
		return true, err
	}
	account, err := worker.accounts.FindByID(ctx, invitation.AccountID)
	if errors.Is(err, accountrepo.ErrNotFound) {
		return true, worker.repository.Suppress(ctx, invitation, constants.AccountIneligible)
	}
	if err != nil {
		return true, err
	}
	if utils.IsNull(account.TenantID) || utils.IsEmpty(*account.TenantID) {
		return true, worker.repository.Suppress(ctx, invitation, constants.AccountIneligible)
	}
	tenant := *account.TenantID
	var sendErr error
	err = worker.locker.Run(ctx, tenant, func(tx context.Context) error {
		owned, err := worker.repository.LockClaim(tx, invitation, time.Now().UTC())
		if err != nil || !owned {
			return err
		}
		reason, err := worker.suppressionReason(tx, tenant, invitation, data)
		if err != nil {
			return err
		}
		if utils.IsNotEmpty(reason) {
			return worker.repository.Suppress(tx, invitation, reason)
		}

		mail := mailhelpers.Mail{DeliveryID: invitation.ID, Title: data.Title, Name: data.Name, Description: data.Description, Button: data.Button, URL: data.URL, Minutes: data.Minutes}
		sendCtx, cancel := context.WithTimeout(tx, constants.SendTimeout)
		defer cancel()
		sendErr = mailhelpers.Send(sendCtx, worker.client, tenant, invitation.Email, mail)
		if errors.Is(sendErr, integrationclient.ErrMailDeliveryUncertain) || errors.Is(sendErr, integrationclient.ErrMailDeliveryConflict) {
			return worker.repository.Suppress(tx, invitation, constants.DeliveryUncertain)
		}
		if sendErr != nil {
			delay := time.Duration(1<<min(invitation.Attempts+1, constants.RetryExponentLimit)) * time.Second
			return worker.repository.Retry(tx, invitation.ID, time.Now().UTC().Add(delay))
		}
		return worker.repository.Delivered(tx, invitation.ID)
	})
	if err != nil {
		return true, err
	}
	return true, sendErr
}
