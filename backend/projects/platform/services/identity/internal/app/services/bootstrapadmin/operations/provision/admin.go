// Command bootstrap-admin provisions the first Identity administrator from an
// operator-controlled terminal. It is never registered as an HTTP route.
package bootstrapadmin

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/mail"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	coreid "grovehub/libs/core/id"
	foundationaccessor "grovehub/services/identity/internal/app/accessor/foundation"
	authorityconstants "grovehub/services/identity/internal/app/repository/authority/constants"
	passwords "grovehub/services/identity/internal/app/services/credential/helpers"
)

// Run is a privileged operator entrypoint, never an HTTP handler.
func Run() error {
	return RunArgs(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
}

func RunArgs(args []string, input io.Reader, output, diagnostics io.Writer) error {
	return RunArgsWithFoundation(args, input, output, diagnostics, nil)
}

type FoundationClientFactory func(*gorm.DB) (foundationaccessor.Accessor, error)

func RunArgsWithFoundation(args []string, input io.Reader, output, diagnostics io.Writer, foundationFactory FoundationClientFactory) error {
	flags := flag.NewFlagSet("identity-bootstrap-admin", flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	var email, first, last, tenant, personGID string
	var passwordStdin, confirm bool
	flags.StringVar(&email, "email", "", "Initial administrator email")
	flags.StringVar(&first, "first-name", "", "First name for a new Foundation Person")
	flags.StringVar(&last, "last-name", "", "Last name for a new Foundation Person")
	flags.StringVar(&tenant, "tenant-id", "", "Non-empty tenant scope")
	flags.StringVar(&personGID, "person-gid", "", "Optional existing ACTIVE Foundation Person UUID")
	flags.BoolVar(&passwordStdin, "password-stdin", false, "Read the password from stdin (never from flags)")
	flags.BoolVar(&confirm, "confirm-bootstrap", false, "Explicitly authorize one-time provisioning")
	if err := flags.Parse(args); err != nil {
		return err
	}

	if !confirm || !passwordStdin || len(flags.Args()) != 0 {
		return errors.New("required: --confirm-bootstrap --password-stdin --email --tenant-id (and --first-name/--last-name for a new person)")
	}
	email = strings.ToLower(strings.TrimSpace(email))
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || address.Name != "" || len(email) > 254 {
		return errors.New("invalid email")
	}
	tenantUUID, err := uuid.Parse(tenant)
	if err != nil || tenantUUID == uuid.Nil || tenantUUID.String() != tenant {
		return errors.New("tenant-id must be a canonical Registry tenant UUID")
	}
	if personGID != "" {
		parsed, err := uuid.Parse(personGID)
		if err != nil {
			return errors.New("invalid person-gid UUID")
		}
		personGID = parsed.String()
	} else {
		first, last = strings.TrimSpace(first), strings.TrimSpace(last)
		if first == "" || last == "" || len(first) > 100 || len(last) > 100 {
			return errors.New("first-name and last-name must be 1-100 characters")
		}
	}
	if os.Getenv("DATABASE_URL") == "" {
		return errors.New("DATABASE_URL is missing")
	}

	reader := bufio.NewReaderSize(input, 512)
	password, err := reader.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return errors.New("could not read password from stdin")
	}
	password = strings.TrimSuffix(strings.TrimSuffix(password, "\n"), "\r")
	if len(password) < 12 || len(password) > 256 {
		return errors.New("password must be between 12 and 256 bytes")
	}
	hash, err := passwords.HashPassword(password)
	password = ""
	if err != nil {
		return fmt.Errorf("password hashing failed: %w", err)
	}

	db, err := coredatabase.NewDB(os.Getenv("DATABASE_URL"))
	if err != nil {
		return fmt.Errorf("database connection: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return validateInitialTenant(tx, tenant) }); err != nil {
		return fmt.Errorf("bootstrap preflight refused: %w", err)
	}
	if foundationFactory == nil {
		return errors.New("Foundation Person accessor is required for administrator provisioning")
	}
	foundation, err := foundationFactory(db)
	if err != nil || foundation == nil {
		return errors.New("could not initialize Foundation Person accessor")
	}
	personGID, err = resolveFoundationPerson(ctx, foundation, email, first, last, personGID)
	if err != nil {
		return err
	}
	accountID, err := coreid.NewUUIDv7()
	if err != nil {
		return err
	}
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := validateInitialTenant(tx, tenant); err != nil {
			return err
		}

		now := time.Now().UTC()
		if err := tx.Exec("INSERT INTO identity.accounts (account_id, person_gid, tenant_id, email, status, version, search_details, created_at, updated_at) VALUES (?, ?, ?, ?, 'ACTIVE', 1, ?, ?, ?)", accountID, personGID, tenant, email, email, now, now).Error; err != nil {
			return err
		}
		if err := tx.Exec("INSERT INTO identity.password_credentials (account_id, password_hash, password_changed_at, version, created_at, updated_at) VALUES (?, ?,  ?, 1, ?, ?)", accountID, hash, now, now, now).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("transaction rolled back: %w", err)
	}
	fmt.Fprintf(output, "Initial account created successfully.\nAccount ID: %s\nTenant ID: %s\n", accountID, tenant)
	fmt.Fprintln(output, "No RBAC grants have been assigned. Use identity-rbac-provision bootstrap with a reviewed manifest.")
	fmt.Fprintln(output, "No password or session secret was printed.")
	return nil
}

func validateInitialTenant(tx *gorm.DB, tenant string) error {
	if err := tx.Exec(authorityconstants.LockGlobalExclusive).Error; err != nil {
		return err
	}
	// Serializes concurrent bootstrap commands on the same PostgreSQL DB.
	if err := tx.Exec("SELECT pg_advisory_xact_lock(743029, 119033)").Error; err != nil {
		return err
	}
	var count int64
	if err := tx.Raw("SELECT COUNT(*) FROM identity.accounts WHERE tenant_id = ?", tenant).Scan(&count).Error; err != nil {
		return err
	}
	var initialized bool
	if err := tx.Raw("SELECT EXISTS (SELECT 1 FROM identity.tenant_rbac_provision_receipts WHERE tenant_id = ?)", tenant).Scan(&initialized).Error; err != nil {
		return err
	}
	if initialized || count >= 3 {
		return errors.New("tenant already provisioned or initial account limit reached")
	}
	if err := tx.Raw("SELECT COUNT(*) FROM identity.account_roles WHERE tenant_id = ?", tenant).Scan(&count).Error; err != nil {
		return err
	}
	if count != 0 {
		return errors.New("tenant already has role assignments")
	}
	return nil
}

func resolveFoundationPerson(ctx context.Context, client foundationaccessor.Accessor, email, first, last, personGID string) (string, error) {
	var person foundationaccessor.Person
	var err error
	if personGID != "" {
		person, err = client.GetPersonByGID(ctx, foundationaccessor.GetPersonByGIDRequest{Params: foundationaccessor.PersonByGID{GID: personGID}})
	} else {
		person, err = client.ResolvePerson(ctx, foundationaccessor.ResolvePersonRequest{RequestBody: foundationaccessor.ResolvePerson{
			Email: email, Names: foundationaccessor.PersonNames{FirstName: first, LastName: last},
		}})
	}
	if err != nil {
		return "", errors.New("Foundation Person resolution failed; retry after verifying the Person record")
	}
	if person.Status != "ACTIVE" {
		return "", errors.New("Foundation Person must be ACTIVE")
	}
	for _, contact := range person.Contacts.Emails {
		if strings.EqualFold(strings.TrimSpace(contact.Value), email) {
			return person.GID, nil
		}
	}
	return "", errors.New("email must belong to the selected Foundation Person")
}
