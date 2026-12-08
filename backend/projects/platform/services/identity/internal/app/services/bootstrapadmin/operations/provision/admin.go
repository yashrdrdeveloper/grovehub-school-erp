// Command bootstrap-admin provisions the first Identity administrator from an
// operator-controlled terminal. It is never registered as an HTTP route.
package bootstrapadmin

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	errorconstants "grovehub/services/identity/internal/app/constants/error"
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
	configconstants "grovehub/services/identity/internal/app/config/constants"
	authorityconstants "grovehub/services/identity/internal/app/repository/authority/constants"
	"grovehub/services/identity/internal/app/services/bootstrapadmin/operations/provision/constants"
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
	flags := flag.NewFlagSet(constants.CommandName, flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	var email, first, last, tenant, personGID string
	var passwordStdin, confirm bool
	flags.StringVar(&email, constants.EmailFlagName, "", constants.EmailFlagDescription)
	flags.StringVar(&first, constants.FirstNameFlagName, "", constants.FirstNameFlagDescription)
	flags.StringVar(&last, constants.LastNameFlagName, "", constants.LastNameFlagDescription)
	flags.StringVar(&tenant, constants.TenantFlagName, "", constants.TenantFlagDescription)
	flags.StringVar(&personGID, constants.PersonGIDFlagName, "", constants.PersonGIDFlagDescription)
	flags.BoolVar(&passwordStdin, constants.PasswordStdinFlagName, false, constants.PasswordStdinFlagDescription)
	flags.BoolVar(&confirm, constants.ConfirmBootstrapFlagName, false, constants.ConfirmBootstrapFlagDescription)
	if err := flags.Parse(args); err != nil {
		return err
	}

	if !confirm || !passwordStdin || len(flags.Args()) != 0 {
		return errors.New(errorconstants.RequiredConfirmBootstrapPasswordStdinEmailTenantIdAndFirstNameLastNameForANewPersonMessage)
	}
	email = strings.ToLower(strings.TrimSpace(email))
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || address.Name != "" || len(email) > constants.MaximumEmailBytes {
		return errors.New(errorconstants.InvalidEmailMessage)
	}
	tenantUUID, err := uuid.Parse(tenant)
	if err != nil || tenantUUID == uuid.Nil || tenantUUID.String() != tenant {
		return errors.New(errorconstants.TenantIdMustBeACanonicalRegistryTenantUUIDMessage)
	}
	if personGID != "" {
		parsed, err := uuid.Parse(personGID)
		if err != nil {
			return errors.New(errorconstants.InvalidPersonGidUUIDMessage)
		}
		personGID = parsed.String()
	} else {
		first, last = strings.TrimSpace(first), strings.TrimSpace(last)
		if first == "" || last == "" || len(first) > constants.MaximumPersonNameBytes || len(last) > constants.MaximumPersonNameBytes {
			return errors.New(errorconstants.FirstNameAndLastNameMustBe1100CharactersMessage)
		}
	}
	if os.Getenv(configconstants.DatabaseURL) == "" {
		return errors.New(errorconstants.DATABASEURLIsMissingMessage)
	}

	reader := bufio.NewReaderSize(input, constants.PasswordInputBufferBytes)
	password, err := reader.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return errors.New(errorconstants.CouldNotReadPasswordFromStdinMessage)
	}
	password = strings.TrimSuffix(strings.TrimSuffix(password, "\n"), "\r")
	if len(password) < constants.MinimumPasswordBytes || len(password) > constants.MaximumPasswordBytes {
		return errors.New(errorconstants.PasswordMustBeBetween12And256BytesMessage)
	}
	hash, err := passwords.HashPassword(password)
	password = ""
	if err != nil {
		return fmt.Errorf(errorconstants.PasswordHashingFailedFormat, err)
	}

	db, err := coredatabase.NewDB(os.Getenv(configconstants.DatabaseURL))
	if err != nil {
		return fmt.Errorf(errorconstants.DatabaseConnectionFailedFormat, err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()
	ctx, cancel := context.WithTimeout(context.Background(), constants.OperationTimeout)
	defer cancel()
	if err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return validateInitialTenant(tx, tenant) }); err != nil {
		return fmt.Errorf(errorconstants.BootstrapPreflightRefusedFormat, err)
	}
	if foundationFactory == nil {
		return errors.New(errorconstants.FoundationPersonAccessorIsRequiredForAdministratorProvisioningMessage)
	}
	foundation, err := foundationFactory(db)
	if err != nil || foundation == nil {
		return errors.New(errorconstants.CouldNotInitializeFoundationPersonAccessorMessage)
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
		if err := tx.Exec(constants.CreateInitialAccount, accountID, personGID, tenant, email, domainconstants.Active, constants.InitialAccountVersion, email, now, now).Error; err != nil {
			return err
		}
		if err := tx.Exec(constants.CreateInitialPasswordCredential, accountID, hash, now, constants.InitialCredentialVersion, now, now).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf(errorconstants.BootstrapTransactionRolledBackFormat, err)
	}
	fmt.Fprintf(output, constants.InitialAccountCreatedNotice, accountID, tenant)
	fmt.Fprintln(output, constants.NoRBACGrantsNotice)
	fmt.Fprintln(output, constants.NoPasswordOrSessionSecretNotice)
	return nil
}

func validateInitialTenant(tx *gorm.DB, tenant string) error {
	if err := tx.Exec(authorityconstants.LockGlobalExclusive).Error; err != nil {
		return err
	}
	// Serializes concurrent bootstrap commands on the same PostgreSQL DB.
	if err := tx.Exec(constants.BootstrapAdvisoryLock, constants.BootstrapLockNamespace, constants.BootstrapLockID).Error; err != nil {
		return err
	}
	var count int64
	if err := tx.Raw(constants.AccountCountByTenant, tenant).Scan(&count).Error; err != nil {
		return err
	}
	var initialized bool
	if err := tx.Raw(constants.RbacReceiptExistsByTenant, tenant).Scan(&initialized).Error; err != nil {
		return err
	}
	if initialized || count >= constants.MaximumInitialAccounts {
		return errors.New(errorconstants.TenantAlreadyProvisionedOrInitialAccountLimitReachedMessage)
	}
	if err := tx.Raw(constants.RoleAssignmentCountByTenant, tenant).Scan(&count).Error; err != nil {
		return err
	}
	if count != 0 {
		return errors.New(errorconstants.TenantAlreadyHasRoleAssignmentsMessage)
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
		return "", errors.New(errorconstants.FoundationPersonResolutionFailedRetryAfterVerifyingThePersonRecordMessage)
	}
	if person.Status != "ACTIVE" {
		return "", errors.New(errorconstants.FoundationPersonMustBeACTIVEMessage)
	}
	for _, contact := range person.Contacts.Emails {
		if strings.EqualFold(strings.TrimSpace(contact.Value), email) {
			return person.GID, nil
		}
	}
	return "", errors.New(errorconstants.EmailMustBelongToTheSelectedFoundationPersonMessage)
}
