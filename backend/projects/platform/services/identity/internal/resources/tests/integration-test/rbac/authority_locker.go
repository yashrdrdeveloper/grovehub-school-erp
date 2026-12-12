package rbac_test

import (
	"gorm.io/gorm"
	approvalapi "grovehub/services/identity/internal/app/services/approvalpolicy"

	coredb "grovehub/libs/core/database"
	accountimpl "grovehub/services/identity/internal/app/repository/account/impl"
	accountroleimpl "grovehub/services/identity/internal/app/repository/accountrole/impl"
	approvalpolicyrepoimpl "grovehub/services/identity/internal/app/repository/approvalpolicy/impl"
	approvalpolicyreceiptimpl "grovehub/services/identity/internal/app/repository/approvalpolicyreceipt/impl"
	approvalpolicystepimpl "grovehub/services/identity/internal/app/repository/approvalpolicystep/impl"
	rolepermissionimpl "grovehub/services/identity/internal/app/repository/rolepermission/impl"
	receiptimpl "grovehub/services/identity/internal/app/repository/tenantrbacprovisionreceipt/impl"
	policyimpl "grovehub/services/identity/internal/app/services/approvalpolicy/operations/provision/impl"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	authorityimpl "grovehub/services/identity/internal/app/services/authorization/authority/impl"
	authorizationrepo "grovehub/services/identity/internal/app/services/authorization/readmodel"
	authorizationimpl "grovehub/services/identity/internal/app/services/authorization/readmodel/impl"
	provisionreadinessimpl "grovehub/services/identity/internal/app/services/rbacprovision/readiness/impl"
	locks "grovehub/services/identity/internal/app/transactions/advisorylock/impl"
	authorizationtximpl "grovehub/services/identity/internal/app/transactions/authorization/impl"
)

func newAuthorityLocker(db *gorm.DB) authority.Locker {
	return authorityimpl.New(coredb.NewUnitOfWork(db), locks.New(db))
}

func newAdministratorReader(db *gorm.DB) authority.AdministratorReader {
	return authorityimpl.NewAdministratorReader(accountroleimpl.NewAdministratorCounter(db))
}

func newGlobalGuard(db *gorm.DB) authority.GlobalGuard {
	return authorityimpl.NewGlobalGuard(coredb.NewUnitOfWork(db), locks.New(db), accountimpl.NewTenantScopeReader(db), receiptimpl.NewReader(db), newAdministratorReader(db))
}

func newPolicyReadiness(db *gorm.DB, locker authority.Locker) approvalapi.Readiness {
	return policyimpl.NewReadiness(locker, provisionreadinessimpl.NewReadiness(receiptimpl.NewReader(db)), newAdministratorReader(db), approvalpolicyrepoimpl.New(db), approvalpolicystepimpl.New(db), approvalpolicyreceiptimpl.New(db), rolepermissionimpl.NewReviewerEligibilityReader(db))
}

func newPolicyProvisioner(db *gorm.DB) approvalapi.Provisioner {
	locks := locks.New(db)
	policies := approvalpolicyrepoimpl.New(db)
	steps := approvalpolicystepimpl.New(db)
	receipts := approvalpolicyreceiptimpl.New(db)
	reviewers := rolepermissionimpl.NewReviewerEligibilityReader(db)
	return policyimpl.New(coredb.NewUnitOfWork(db), locks, provisionreadinessimpl.NewReadiness(receiptimpl.NewReader(db)), newAdministratorReader(db), accountimpl.New(db), policies, steps, receipts, reviewers)
}

func newAuthorizationReadModel(db *gorm.DB) authorizationrepo.Repository {
	return authorizationimpl.New(authorizationtximpl.NewSnapshotReader(db))
}
