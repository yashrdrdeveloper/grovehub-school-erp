package impl

import (
	"context"
	"encoding/json"
	"errors"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	kind "grovehub/services/identity/internal/app/constants/approval"
	approvalpolicyrepo "grovehub/services/identity/internal/app/repository/approvalpolicy"
	"grovehub/services/identity/internal/app/repository/approvalpolicyreceipt"
	"grovehub/services/identity/internal/app/repository/approvalpolicystep"
	"grovehub/services/identity/internal/app/repository/rolepermission"
	"grovehub/services/identity/internal/app/services/approvalpolicy"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	"grovehub/services/identity/internal/app/services/rbacprovision"
)

type Readiness struct {
	locker         authority.Locker
	provisioning   rbacprovision.Readiness
	administrators authority.AdministratorReader
	policies       approvalpolicyrepo.Repository
	steps          approvalpolicystep.Repository
	receipts       approvalpolicyreceipt.Repository
	reviewers      rolepermission.ReviewerEligibilityReader
}

var _ approvalpolicy.Readiness = (*Readiness)(nil)

func NewReadiness(locker authority.Locker, provisioning rbacprovision.Readiness, administrators authority.AdministratorReader, policies approvalpolicyrepo.Repository, steps approvalpolicystep.Repository, receipts approvalpolicyreceipt.Repository, reviewers rolepermission.ReviewerEligibilityReader) approvalpolicy.Readiness {
	return &Readiness{locker: locker, provisioning: provisioning, administrators: administrators, policies: policies, steps: steps, receipts: receipts, reviewers: reviewers}
}

func (reader *Readiness) Require(ctx context.Context, tenantID string) error {
	if utils.IsNull(ctx) || utils.IsNull(reader) {
		return coredatabase.ErrMissingDatabase
	}
	if utils.IsNull(reader.locker) || utils.IsNull(reader.provisioning) || utils.IsNull(reader.administrators) {
		return approvalpolicy.ErrNotReady
	}
	if utils.IsNull(reader.policies) || utils.IsNull(reader.steps) || utils.IsNull(reader.receipts) || utils.IsNull(reader.reviewers) {
		return coredatabase.ErrMissingDatabase
	}
	return reader.locker.Run(ctx, tenantID, func(tx context.Context) error {
		if err := reader.provisioning.Require(tx, tenantID); err != nil {
			return err
		}
		count, err := reader.administrators.Count(tx, tenantID)
		if err != nil {
			return err
		}
		if count < 1 {
			return approvalpolicy.ErrNotReady
		}
		return reader.requirePolicies(tx, tenantID)
	})
}

func (reader *Readiness) requirePolicies(ctx context.Context, tenantID string) error {
	receipt, err := reader.receipts.LatestByTenant(ctx, tenantID)
	if err != nil {
		if errors.Is(err, approvalpolicyreceipt.ErrNotFound) {
			return approvalpolicy.ErrNotReady
		}
		return err
	}
	var value approvalpolicy.Receipt
	if json.Unmarshal(receipt.Result, &value) != nil || utils.IsNotEqual(len(value.Policies), kind.RequiredPolicyCount) {
		return approvalpolicy.ErrNotReady
	}
	expected := map[kind.RequestType]bool{kind.AccountLifecycleChange: true, kind.RoleLifecycleChange: true, kind.RolePermissionChange: true, kind.RoleAssignmentChange: true}
	for _, revision := range value.Policies {
		if !expected[revision.Type] || revision.Version < 1 {
			return approvalpolicy.ErrNotReady
		}
		delete(expected, revision.Type)
		if err := requireRevision(ctx, tenantID, revision, reader.policies, reader.steps, reader.reviewers); err != nil {
			return err
		}
	}
	return nil
}
