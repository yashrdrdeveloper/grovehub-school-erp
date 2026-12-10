package rbacprovisioncli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	errorconstants "grovehub/services/identity/internal/app/constants/error"
	"io"
	"os"

	"github.com/google/uuid"
	coredb "grovehub/libs/core/database"
	configconstants "grovehub/services/identity/internal/app/config/constants"
	accountimpl "grovehub/services/identity/internal/app/repository/account/impl"
	accountroleimpl "grovehub/services/identity/internal/app/repository/accountrole/impl"
	approvalpolicyrepoimpl "grovehub/services/identity/internal/app/repository/approvalpolicy/impl"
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
	cliconstants "grovehub/services/identity/internal/app/services/rbacprovision/operations/cli/constants"
	"grovehub/services/identity/internal/app/services/rbacprovision/operations/cli/helpers"
	provisionimpl "grovehub/services/identity/internal/app/services/rbacprovision/operations/provision/impl"
	provisionreadinessimpl "grovehub/services/identity/internal/app/services/rbacprovision/readiness/impl"
)

func Run(args []string, output, diagnostics io.Writer) error {
	if len(args) == 0 || (args[0] != cliconstants.BootstrapCommand && args[0] != cliconstants.PoliciesCommand) {
		return errors.New(errorconstants.ExpectedBootstrapOrPoliciesMessage)
	}
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	var tenant, database, operator, input, digest string
	var confirm bool
	flags.StringVar(&tenant, cliconstants.TenantFlag, "", cliconstants.TenantFlagDescription)
	flags.StringVar(&database, cliconstants.DatabaseFlag, "", cliconstants.DatabaseFlagDescription)
	flags.StringVar(&operator, cliconstants.OperatorIDFlag, "", cliconstants.OperatorIDFlagDescription)
	flags.StringVar(&input, cliconstants.InputFlag, "", cliconstants.InputFlagDescription)
	flags.StringVar(&digest, cliconstants.SHA256Flag, "", cliconstants.SHA256FlagDescription)
	flags.BoolVar(&confirm, cliconstants.ConfirmOfflineMaintenanceFlag, false, cliconstants.ConfirmOfflineMaintenanceDescription)
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	id, err := uuid.Parse(tenant)
	if err != nil || id == uuid.Nil || id.String() != tenant || !confirm || database == "" || flags.NArg() != 0 {
		return errors.New(errorconstants.ExactTenantUUIDDatabaseAndOfflineConfirmationRequiredMessage)
	}
	data, err := helpers.ReadReviewed(input, digest)
	if err != nil {
		return err
	}
	dsn := os.Getenv(configconstants.DatabaseURL)
	if dsn == "" {
		return errors.New(errorconstants.DATABASEURLIsMissingMessage)
	}
	db, err := coredb.NewDB(dsn)
	if err != nil {
		return errors.New(errorconstants.CouldNotConnectToConfiguredDatabaseMessage)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()
	ctx, cancel := context.WithTimeout(context.Background(), cliconstants.MaximumExecutionTime)
	defer cancel()
	var actual string
	if err := db.WithContext(ctx).Raw(cliconstants.CurrentDatabaseQuery).Scan(&actual).Error; err != nil {
		return err
	}
	if actual != database {
		return errors.New(errorconstants.ConfiguredDatabaseDoesNotMatchDatabaseMessage)
	}
	administrators := authorityimpl.NewAdministratorReader(db)
	if args[0] == "bootstrap" {
		var manifest rbacprovision.Manifest
		if err := helpers.Decode(data, &manifest); err != nil {
			return err
		}
		if manifest.TenantID != tenant {
			return errors.New(errorconstants.ManifestTenantMismatchMessage)
		}
		result, err := provisionimpl.New(db, administrators, featureimpl.New(db), permissionimpl.New(db), permissionimpl.NewTenantCatalogReader(db), tenantfeatureimpl.New(db), roleimpl.NewProvisioningRepository(db), rolepersonaimpl.New(db), rolepermissionimpl.NewProvisioningRepository(db), accountroleimpl.NewProvisioningRepository(db), accountimpl.NewVersionWriter(db), accountimpl.NewProvisioningLocker(db), accountroleimpl.NewTenantCounter(db), roleimpl.NewTenantCounter(db), tenantrbacreceiptimpl.New(db), tenantrbacreceiptimpl.NewReader(db)).Apply(ctx, manifest, operator, digest)
		if err != nil {
			return err
		}
		return json.NewEncoder(output).Encode(result)
	}
	var manifest approvalpolicy.Manifest
	if err := helpers.Decode(data, &manifest); err != nil {
		return err
	}
	if manifest.TenantID != tenant {
		return errors.New(errorconstants.ManifestTenantMismatchMessage)
	}
	result, err := policyimpl.New(db, provisionreadinessimpl.NewReadiness(tenantrbacreceiptimpl.NewReader(db)), administrators, approvalpolicyrepoimpl.New(db)).Apply(ctx, manifest, operator, digest)
	if err != nil {
		return err
	}
	return json.NewEncoder(output).Encode(result)
}
