package impl

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"os"

	"github.com/google/uuid"
	configconstants "grovehub/services/identity/internal/app/config/constants"
	errorconstants "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/services/approvalpolicy"
	"grovehub/services/identity/internal/app/services/rbacprovision"
	cli "grovehub/services/identity/internal/app/services/rbacprovision/operations/cli"
	cliconstants "grovehub/services/identity/internal/app/services/rbacprovision/operations/cli/constants"
	"grovehub/services/identity/internal/app/services/rbacprovision/operations/cli/helpers"
)

func NewRunner(factory cli.RuntimeFactory) cli.Runner {
	return func(args []string, output, diagnostics io.Writer) error {
		return run(args, output, diagnostics, factory)
	}
}

func run(args []string, output, diagnostics io.Writer, factory cli.RuntimeFactory) error {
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
	if factory == nil {
		return errors.New(errorconstants.CouldNotConnectToConfiguredDatabaseMessage)
	}
	runtime, err := factory(dsn)
	if err != nil {
		return errors.New(errorconstants.CouldNotConnectToConfiguredDatabaseMessage)
	}
	defer runtime.Close()
	ctx, cancel := context.WithTimeout(context.Background(), cliconstants.MaximumExecutionTime)
	defer cancel()
	actual, err := runtime.CurrentDatabase(ctx)
	if err != nil {
		return err
	}
	if actual != database {
		return errors.New(errorconstants.ConfiguredDatabaseDoesNotMatchDatabaseMessage)
	}
	if args[0] == cliconstants.BootstrapCommand {
		var manifest rbacprovision.Manifest
		if err := helpers.Decode(data, &manifest); err != nil {
			return err
		}
		if manifest.TenantID != tenant {
			return errors.New(errorconstants.ManifestTenantMismatchMessage)
		}
		result, err := runtime.Bootstrap(ctx, manifest, operator, digest)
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
	result, err := runtime.Policies(ctx, manifest, operator, digest)
	if err != nil {
		return err
	}
	return json.NewEncoder(output).Encode(result)
}
