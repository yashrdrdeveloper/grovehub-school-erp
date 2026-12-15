package impl

import (
	"context"
	"errors"
	"time"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/session"
	integrationclient "grovehub/services/identity/internal/app/accessor/integration"
	constants "grovehub/services/identity/internal/app/constants/authentication"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	"grovehub/services/identity/internal/app/entity"
	auditproducer "grovehub/services/identity/internal/app/events/producers/audit"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountrole"
	invitationrepo "grovehub/services/identity/internal/app/repository/invitation"
	tokenrepo "grovehub/services/identity/internal/app/repository/passwordtoken"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	authrepo "grovehub/services/identity/internal/app/services/authorization/readmodel"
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
	client      integrationclient.Accessor
	codec       codec.Codec
	tenantState session.TenantStateLookup
	unit        coredatabase.UnitOfWork
	audit       auditproducer.Producer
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
		unit:        input.Unit,
		audit:       input.Audit,
	}
}

func (worker *Worker) RunOnce(ctx context.Context) (bool, error) {
	if utils.IsNull(ctx) || utils.IsNull(worker) || utils.IsNull(worker.codec) || utils.IsNull(worker.repository) || utils.IsNull(worker.accounts) || utils.IsNull(worker.tokens) || utils.IsNull(worker.locker) || utils.IsNull(worker.assignments) || utils.IsNull(worker.snapshots) || utils.IsNull(worker.tenantState) || utils.IsNull(worker.unit) || utils.IsNull(worker.audit) {
		return false, invitationcontract.ErrWorkerUnavailable
	}
	ctx = session.WithTenantStateLookup(ctx, worker.tenantState)
	var invitation entity.Invitation
	var claimed bool
	now := time.Now().UTC()
	err := worker.unit.Run(ctx, func(tx context.Context) error {
		var err error
		invitation, claimed, err = worker.repository.Claim(tx, now)
		if err != nil || !claimed {
			return err
		}
		account, err := worker.accounts.FindByID(tx, invitation.AccountID)
		if errors.Is(err, accountrepo.ErrNotFound) {
			return mailhelpers.RecordDelivery(tx, worker.audit, "", invitation, eventconstants.Claimed, "", nil, now)
		}
		if err != nil {
			return err
		}
		tenant := ""
		if utils.IsNotNull(account.TenantID) {
			tenant = *account.TenantID
		}
		return mailhelpers.RecordDelivery(tx, worker.audit, tenant, invitation, eventconstants.Claimed, "", nil, now)
	})
	if err != nil || !claimed {
		return claimed, err
	}
	data, err := worker.codec.Decrypt(invitation)
	if err != nil {
		return true, err
	}
	account, err := worker.accounts.FindByID(ctx, invitation.AccountID)
	if errors.Is(err, accountrepo.ErrNotFound) {
		return true, worker.suppress(ctx, "", invitation, constants.AccountIneligible)
	}
	if err != nil {
		return true, err
	}
	if utils.IsNull(account.TenantID) || utils.IsEmpty(*account.TenantID) {
		return true, worker.suppress(ctx, "", invitation, constants.AccountIneligible)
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
			return worker.suppress(tx, tenant, invitation, reason)
		}

		mail := mailhelpers.Mail{DeliveryID: invitation.ID, Title: data.Title, Name: data.Name, Description: data.Description, Button: data.Button, URL: data.URL, Minutes: data.Minutes}
		sendCtx, cancel := context.WithTimeout(tx, constants.SendTimeout)
		defer cancel()
		if utils.IsNull(worker.client) {
			sendErr = invitationcontract.ErrWorkerUnavailable
		} else {
			sendErr = mailhelpers.Send(sendCtx, worker.client, tenant, invitation.Email, mail)
		}
		if errors.Is(sendErr, integrationclient.ErrMailDeliveryUncertain) || errors.Is(sendErr, integrationclient.ErrMailDeliveryConflict) {
			return worker.suppress(tx, tenant, invitation, constants.DeliveryUncertain)
		}
		if sendErr != nil {
			delay := time.Duration(1<<min(invitation.Attempts+1, constants.RetryExponentLimit)) * time.Second
			return worker.retry(tx, tenant, invitation.ID, time.Now().UTC().Add(delay))
		}
		return worker.delivered(tx, tenant, invitation.ID)
	})
	if err != nil {
		return true, err
	}
	return true, sendErr
}

func (worker *Worker) suppress(ctx context.Context, tenant string, invitation entity.Invitation, reason string) error {
	at := time.Now().UTC()
	entry, err := worker.repository.Suppress(ctx, invitation, reason)
	if err != nil {
		return err
	}
	return mailhelpers.RecordDelivery(ctx, worker.audit, tenant, entry, eventconstants.Suppressed, reason, nil, at)
}

func (worker *Worker) retry(ctx context.Context, tenant, id string, next time.Time) error {
	at := time.Now().UTC()
	entry, err := worker.repository.Retry(ctx, id, next)
	if err != nil {
		return err
	}
	return mailhelpers.RecordDelivery(ctx, worker.audit, tenant, entry, eventconstants.RetryScheduled, eventconstants.ReasonDeliveryFailed, &next, at)
}

func (worker *Worker) delivered(ctx context.Context, tenant, id string) error {
	at := time.Now().UTC()
	entry, err := worker.repository.Delivered(ctx, id)
	if err != nil {
		return err
	}
	return mailhelpers.RecordDelivery(ctx, worker.audit, tenant, entry, eventconstants.Delivered, "", nil, at)
}
