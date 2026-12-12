package impl

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	domain "grovehub/services/identity/internal/app/constants/domain"
	"grovehub/services/identity/internal/app/entity"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	policyrepo "grovehub/services/identity/internal/app/repository/approvalpolicy"
	policyreceiptrepo "grovehub/services/identity/internal/app/repository/approvalpolicyreceipt"
	policysteprepo "grovehub/services/identity/internal/app/repository/approvalpolicystep"
	rolepermissionrepo "grovehub/services/identity/internal/app/repository/rolepermission"
	"grovehub/services/identity/internal/app/services/approvalpolicy"
	provisioncontract "grovehub/services/identity/internal/app/services/approvalpolicy/operations/provision"
	"grovehub/services/identity/internal/app/services/approvalpolicy/operations/provision/helpers"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	"grovehub/services/identity/internal/app/services/rbacprovision"
	"grovehub/services/identity/internal/app/transactions/advisorylock"
)

type Provisioner struct {
	uow            coredatabase.UnitOfWork
	locks          advisorylock.Locker
	readiness      rbacprovision.Readiness
	administrators authority.AdministratorReader
	authors        accountrepo.Reader
	steps          policysteprepo.Repository
	receipts       policyreceiptrepo.Repository
	policies       policyrepo.Repository
	reviewers      rolepermissionrepo.ReviewerEligibilityReader
}

var _ provisioncontract.Operation = (*Provisioner)(nil)

func New(uow coredatabase.UnitOfWork, locks advisorylock.Locker, readiness rbacprovision.Readiness, administrators authority.AdministratorReader, authors accountrepo.Reader, policies policyrepo.Repository, steps policysteprepo.Repository, receipts policyreceiptrepo.Repository, reviewers rolepermissionrepo.ReviewerEligibilityReader) provisioncontract.Operation {
	return &Provisioner{uow: uow, locks: locks, readiness: readiness, administrators: administrators, authors: authors, policies: policies, steps: steps, receipts: receipts, reviewers: reviewers}
}

func (writer *Provisioner) Apply(ctx context.Context, manifest approvalpolicy.Manifest, operatorID string, digest string) (approvalpolicy.Receipt, error) {
	if err := helpers.Validate(manifest, operatorID, digest); err != nil {
		return approvalpolicy.Receipt{}, err
	}
	if utils.IsNull(ctx) || utils.IsNull(writer) || utils.IsNull(writer.uow) || utils.IsNull(writer.locks) || utils.IsNull(writer.readiness) || utils.IsNull(writer.administrators) || utils.IsNull(writer.authors) || utils.IsNull(writer.policies) || utils.IsNull(writer.steps) || utils.IsNull(writer.receipts) || utils.IsNull(writer.reviewers) {
		return approvalpolicy.Receipt{}, coredatabase.ErrMissingDatabase
	}
	id, err := uuid.NewRandom()
	if err != nil {
		return approvalpolicy.Receipt{}, err
	}
	receipt := approvalpolicy.Receipt{ReceiptID: id.String(), Policies: make([]approvalpolicy.Activated, 0, len(manifest.Policies))}
	err = writer.uow.Run(ctx, func(tx context.Context) error {
		// Offline only; caller must not already hold tenant authority locks.
		if err := writer.locks.GlobalExclusive(tx); err != nil {
			return err
		}
		if err := writer.locks.ApprovalPolicyProvisioning(tx); err != nil {
			return err
		}
		if err := writer.readiness.Require(tx, manifest.TenantID); err != nil {
			return err
		}
		count, err := writer.administrators.Count(tx, manifest.TenantID)
		if err != nil {
			return err
		}
		if count < 1 {
			return authority.ErrBootstrapRequired
		}
		author, err := writer.authors.FindByID(tx, manifest.AuthorID)
		if errors.Is(err, accountrepo.ErrNotFound) {
			return approvalpolicy.ErrInvalid
		}
		if err != nil {
			return err
		}
		if author.TenantID == nil || utils.IsNotEqual(*author.TenantID, manifest.TenantID) || utils.IsNotEqual(author.Status, domain.Active) {
			return approvalpolicy.ErrInvalid
		}
		for _, revision := range manifest.Policies {
			activated, err := activate(tx, manifest, revision, writer.policies, writer.steps, writer.reviewers)
			if err != nil {
				return err
			}
			receipt.Policies = append(receipt.Policies, activated)
		}
		payload, err := json.Marshal(receipt)
		if err != nil {
			return err
		}
		return writer.receipts.Create(tx, entity.ApprovalPolicyReceipt{ReceiptID: receipt.ReceiptID, TenantID: manifest.TenantID, OperatorID: operatorID, AuthorID: manifest.AuthorID, InputSHA256: digest, Result: payload})
	})
	if err != nil {
		return approvalpolicy.Receipt{}, err
	}
	return receipt, nil
}
