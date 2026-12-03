package rbacprovisioncli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"os"
	"time"

	"github.com/google/uuid"
	coredb "grovehub/libs/core/database"
	"grovehub/services/identity/internal/app/repository/approvalpolicy"
	policyimpl "grovehub/services/identity/internal/app/repository/approvalpolicy/impl"
	authorityimpl "grovehub/services/identity/internal/app/repository/authority/impl"
	"grovehub/services/identity/internal/app/repository/rbacprovision"
	provisionimpl "grovehub/services/identity/internal/app/repository/rbacprovision/impl"
	"grovehub/services/identity/internal/app/services/rbacprovision/operations/cli/helpers"
)

func Run(args []string, output, diagnostics io.Writer) error {
	if len(args) == 0 || (args[0] != "bootstrap" && args[0] != "policies") {
		return errors.New("expected bootstrap or policies")
	}
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	var tenant, database, operator, input, digest string
	var confirm bool
	flags.StringVar(&tenant, "tenant-id", "", "Exact Registry tenant UUID")
	flags.StringVar(&database, "database", "", "Expected PostgreSQL database")
	flags.StringVar(&operator, "operator-id", "", "Operator audit UUID")
	flags.StringVar(&input, "input", "", "Reviewed manifest JSON")
	flags.StringVar(&digest, "sha256", "", "SHA-256 of reviewed bytes")
	flags.BoolVar(&confirm, "confirm-offline-maintenance", false, "Confirm writers stopped and Registry tenant ownership verified")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	id, err := uuid.Parse(tenant)
	if err != nil || id == uuid.Nil || id.String() != tenant || !confirm || database == "" || flags.NArg() != 0 {
		return errors.New("exact tenant UUID, database and offline confirmation required")
	}
	data, err := helpers.ReadReviewed(input, digest)
	if err != nil {
		return err
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL is missing")
	}
	db, err := coredb.NewDB(dsn)
	if err != nil {
		return errors.New("could not connect to configured database")
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	var actual string
	if err := db.WithContext(ctx).Raw("SELECT current_database()").Scan(&actual).Error; err != nil {
		return err
	}
	if actual != database {
		return errors.New("configured database does not match --database")
	}
	administrators := authorityimpl.NewAdministratorReader(db)
	if args[0] == "bootstrap" {
		var manifest rbacprovision.Manifest
		if err := helpers.Decode(data, &manifest); err != nil {
			return err
		}
		if manifest.TenantID != tenant {
			return errors.New("manifest tenant mismatch")
		}
		result, err := provisionimpl.New(db, administrators).Apply(ctx, manifest, operator, digest)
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
		return errors.New("manifest tenant mismatch")
	}
	result, err := policyimpl.New(db, provisionimpl.NewReadiness(db), administrators).Apply(ctx, manifest, operator, digest)
	if err != nil {
		return err
	}
	return json.NewEncoder(output).Encode(result)
}
