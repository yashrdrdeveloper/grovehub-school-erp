package rbacprovision

import (
	"context"

	"gorm.io/gorm"

	coredb "grovehub/libs/core/database"
	accountimpl "grovehub/services/identity/internal/app/repository/account/impl"
	accountroleimpl "grovehub/services/identity/internal/app/repository/accountrole/impl"
	approvalpolicyrepoimpl "grovehub/services/identity/internal/app/repository/approvalpolicy/impl"
	approvalpolicyreceiptimpl "grovehub/services/identity/internal/app/repository/approvalpolicyreceipt/impl"
	approvalpolicystepimpl "grovehub/services/identity/internal/app/repository/approvalpolicystep/impl"
	featureimpl "grovehub/services/identity/internal/app/repository/feature/impl"
	permissionimpl "grovehub/services/identity/internal/app/repository/permission/impl"
	roleimpl "grovehub/services/identity/internal/app/repository/role/impl"
	rolepermissionimpl "grovehub/services/identity/internal/app/repository/rolepermission/impl"
	rolepersonaimpl "grovehub/services/identity/internal/app/repository/rolepersona/impl"
	tenantfeatureimpl "grovehub/services/identity/internal/app/repository/tenantfeature/impl"
	tenantrbacreceiptimpl "grovehub/services/identity/internal/app/repository/tenantrbacprovisionreceipt/impl"
	"grovehub/services/identity/internal/app/services/approvalpolicy"
	policyimpl "grovehub/services/identity/internal/app/services/approvalpolicy/operations/provision/impl"
	authorityimpl "grovehub/services/identity/internal/app/services/authorization/authority/impl"
	"grovehub/services/identity/internal/app/services/rbacprovision"
	cli "grovehub/services/identity/internal/app/services/rbacprovision/operations/cli"
	cliConstants "grovehub/services/identity/internal/app/services/rbacprovision/operations/cli/constants"
	provisionimpl "grovehub/services/identity/internal/app/services/rbacprovision/operations/provision/impl"
	provisionstrategyimpl "grovehub/services/identity/internal/app/services/rbacprovision/operations/provision/strategies/impl"
	provisionreadinessimpl "grovehub/services/identity/internal/app/services/rbacprovision/readiness/impl"
	advisorylockimpl "grovehub/services/identity/internal/app/transactions/advisorylock/impl"
)

type runtime struct {
	db        *gorm.DB
	bootstrap rbacprovision.Repository
	policies  approvalpolicy.Provisioner
}

var _ cli.Runtime = (*runtime)(nil)

func NewRuntime(dsn string) (cli.Runtime, error) {
	db, err := coredb.NewDB(dsn)
	if err != nil {
		return nil, err
	}
	closeOnError := func(err error) (cli.Runtime, error) {
		if sqlDB, dbErr := db.DB(); dbErr == nil {
			_ = sqlDB.Close()
		}
		return nil, err
	}
	administrators := authorityimpl.NewAdministratorReader(accountroleimpl.NewAdministratorCounter(db))
	receiptReader := tenantrbacreceiptimpl.NewReader(db)
	locks := advisorylockimpl.New(db)
	strategy := provisionstrategyimpl.New(
		locks, administrators,
		featureimpl.New(db), permissionimpl.New(db), permissionimpl.NewTenantCatalogReader(db),
		tenantfeatureimpl.New(db), roleimpl.NewProvisioningRepository(db), rolepersonaimpl.New(db),
		rolepermissionimpl.NewProvisioningRepository(db), accountroleimpl.NewProvisioningRepository(db),
		accountimpl.NewVersionWriter(db), accountimpl.NewProvisioningLocker(db),
		accountroleimpl.NewTenantCounter(db), roleimpl.NewTenantCounter(db),
		tenantrbacreceiptimpl.New(db), receiptReader,
	)
	bootstrap := provisionimpl.New(coredb.NewUnitOfWork(db), strategy)
	policyRepo := approvalpolicyrepoimpl.New(db)
	policySteps := approvalpolicystepimpl.New(db)
	policyReceipts := approvalpolicyreceiptimpl.New(db)
	reviewers := rolepermissionimpl.NewReviewerEligibilityReader(db)
	readiness := provisionreadinessimpl.NewReadiness(receiptReader)
	policies := policyimpl.New(coredb.NewUnitOfWork(db), locks, readiness, administrators, accountimpl.New(db), policyRepo, policySteps, policyReceipts, reviewers)
	if bootstrap == nil || policies == nil {
		return closeOnError(coredb.ErrMissingDatabase)
	}
	return &runtime{db: db, bootstrap: bootstrap, policies: policies}, nil
}

func (r *runtime) CurrentDatabase(ctx context.Context) (string, error) {
	var name string
	err := r.db.WithContext(ctx).Raw(cliConstants.CurrentDatabaseQuery).Scan(&name).Error
	return name, err
}

func (r *runtime) Bootstrap(ctx context.Context, manifest rbacprovision.Manifest, operator, digest string) (rbacprovision.Result, error) {
	return r.bootstrap.Apply(ctx, manifest, operator, digest)
}

func (r *runtime) Policies(ctx context.Context, manifest approvalpolicy.Manifest, operator, digest string) (approvalpolicy.Receipt, error) {
	return r.policies.Apply(ctx, manifest, operator, digest)
}

func (r *runtime) Close() error {
	db, err := r.db.DB()
	if err != nil {
		return err
	}
	return db.Close()
}
