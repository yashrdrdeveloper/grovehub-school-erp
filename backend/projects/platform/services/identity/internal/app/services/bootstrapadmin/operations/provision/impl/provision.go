// Command bootstrap-admin provisions the first Identity administrator from an
// operator-controlled terminal. It is never registered as an HTTP route.
package impl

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

	coredb "grovehub/libs/core/database"
	coreid "grovehub/libs/core/id"
	coreutils "grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	foundationpersonconstants "grovehub/services/foundation/client/person/constants"
	foundationaccessor "grovehub/services/identity/internal/app/accessor/foundation"
	configconstants "grovehub/services/identity/internal/app/config/constants"
	"grovehub/services/identity/internal/app/entity"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountmembership"
	provisioncontract "grovehub/services/identity/internal/app/services/bootstrapadmin/operations/provision"
	"grovehub/services/identity/internal/app/services/bootstrapadmin/operations/provision/constants"
	passwords "grovehub/services/identity/internal/app/services/credential/helpers"
)

type Provisioner struct{}

var (
	errTenantAlreadyProvisioned = errors.New(errorconstants.TenantAlreadyProvisionedOrInitialAccountLimitReachedMessage)
	errTenantHasRoleAssignments = errors.New(errorconstants.TenantAlreadyHasRoleAssignmentsMessage)
)

func New() provisioncontract.Operation { return &Provisioner{} }

func (operation *Provisioner) RunArgsWithDependencies(parent context.Context, args []string, input io.Reader, output, diagnostics io.Writer, createDependencies provisioncontract.DependenciesFactory) error {
	if parent == nil {
		return context.Canceled
	}
	flags := flag.NewFlagSet(constants.CommandName, flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	var email, first, last, tenant, personGID string
	var passwordStdin, confirm, checkOnly, attachExisting bool
	flags.StringVar(&email, constants.EmailFlagName, "", constants.EmailFlagDescription)
	flags.StringVar(&first, constants.FirstNameFlagName, "", constants.FirstNameFlagDescription)
	flags.StringVar(&last, constants.LastNameFlagName, "", constants.LastNameFlagDescription)
	flags.StringVar(&tenant, constants.TenantFlagName, "", constants.TenantFlagDescription)
	flags.StringVar(&personGID, constants.PersonGIDFlagName, "", constants.PersonGIDFlagDescription)
	flags.BoolVar(&passwordStdin, constants.PasswordStdinFlagName, false, constants.PasswordStdinFlagDescription)
	flags.BoolVar(&confirm, constants.ConfirmBootstrapFlagName, false, constants.ConfirmBootstrapFlagDescription)
	flags.BoolVar(&checkOnly, constants.CheckOnlyFlagName, false, constants.CheckOnlyFlagDescription)
	flags.BoolVar(&attachExisting, constants.AttachExistingFlagName, false, "attach the existing account to this tenant without changing its password")
	if err := flags.Parse(args); err != nil {
		return err
	}

	if len(flags.Args()) != 0 || (checkOnly && (confirm || passwordStdin || attachExisting)) ||
		(!checkOnly && attachExisting && (confirm || passwordStdin)) || (!checkOnly && !attachExisting && (!confirm || !passwordStdin)) {
		return errors.New(errorconstants.RequiredConfirmBootstrapPasswordStdinEmailTenantIdAndFirstNameLastNameForANewPersonMessage)
	}
	tenantUUID, err := uuid.Parse(tenant)
	if err != nil || tenantUUID == uuid.Nil || tenantUUID.String() != tenant {
		return errors.New(errorconstants.TenantIdMustBeACanonicalRegistryTenantUUIDMessage)
	}
	if coreutils.IsEmpty(os.Getenv(configconstants.DatabaseURL)) {
		return errors.New(errorconstants.DATABASEURLIsMissingMessage)
	}
	if attachExisting {
		return attachExistingAccount(parent, tenant, email, createDependencies, output)
	}
	if checkOnly {
		ctx, cancel := context.WithTimeout(parent, constants.OperationTimeout)
		defer cancel()
		if createDependencies == nil {
			return coredb.ErrMissingDatabase
		}
		dependencies, cleanup, err := createDependencies(ctx)
		if cleanup != nil {
			defer cleanup()
		}
		if err != nil {
			return fmt.Errorf(errorconstants.DatabaseConnectionFailedFormat, err)
		}
		if coreutils.IsNull(dependencies.UnitOfWork) || coreutils.IsNull(dependencies.Locks) || coreutils.IsNull(dependencies.AccountCounter) || coreutils.IsNull(dependencies.AssignmentCounter) || coreutils.IsNull(dependencies.Receipts) || coreutils.IsNull(dependencies.Accounts) || coreutils.IsNull(dependencies.Memberships) {
			return coredb.ErrMissingDatabase
		}
		preflightErr := dependencies.UnitOfWork.Run(ctx, func(tx context.Context) error {
			return validateInitialTenant(tx, tenant, dependencies)
		})
		if preflightErr == nil {
			if email != "" {
				normalizedEmail := strings.ToLower(strings.TrimSpace(email))
				account, accountErr := dependencies.Accounts.FindByEmail(ctx, normalizedEmail)
				if errors.Is(accountErr, accountrepo.ErrNotFound) {
					fmt.Fprintln(output, constants.NewIdentityAccountOutput)
					return nil
				}
				if accountErr != nil {
					return fmt.Errorf(errorconstants.BootstrapPreflightRefusedFormat, accountErr)
				}
				if _, membershipErr := dependencies.Memberships.Find(ctx, tenant, account.AccountID); membershipErr == nil {
					fmt.Fprintln(output, constants.AccessAlreadyPresentOutput)
					return nil
				} else if !errors.Is(membershipErr, accountmembership.ErrNotFound) {
					return fmt.Errorf(errorconstants.BootstrapPreflightRefusedFormat, membershipErr)
				}
				fmt.Fprintln(output, constants.ExistingAccountCanJoinOutput)
				return nil
			}
			fmt.Fprintln(output, constants.TenantEligibleOutput)
			return nil
		}
		if errors.Is(preflightErr, errTenantAlreadyProvisioned) || errors.Is(preflightErr, errTenantHasRoleAssignments) {
			fmt.Fprintln(output, constants.TenantIneligibleOutput)
			return nil
		}
		return fmt.Errorf(errorconstants.BootstrapPreflightRefusedFormat, preflightErr)
	}
	email = strings.ToLower(strings.TrimSpace(email))
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || address.Name != "" || len(email) > constants.MaximumEmailBytes {
		return errors.New(errorconstants.InvalidEmailMessage)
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

	ctx, cancel := context.WithTimeout(parent, constants.OperationTimeout)
	defer cancel()
	if createDependencies == nil {
		return coredb.ErrMissingDatabase
	}
	dependencies, cleanup, err := createDependencies(ctx)
	if cleanup != nil {
		defer cleanup()
	}
	if err != nil {
		return fmt.Errorf(errorconstants.DatabaseConnectionFailedFormat, err)
	}
	if coreutils.IsNull(dependencies.UnitOfWork) || coreutils.IsNull(dependencies.Locks) || coreutils.IsNull(dependencies.Accounts) || coreutils.IsNull(dependencies.Memberships) || coreutils.IsNull(dependencies.AccountCounter) || coreutils.IsNull(dependencies.AssignmentCounter) || coreutils.IsNull(dependencies.Receipts) || coreutils.IsNull(dependencies.Credentials) {
		return coredb.ErrMissingDatabase
	}
	if err := dependencies.UnitOfWork.Run(ctx, func(tx context.Context) error {
		return validateInitialTenant(tx, tenant, dependencies)
	}); err != nil {
		return fmt.Errorf(errorconstants.BootstrapPreflightRefusedFormat, err)
	}
	if dependencies.Foundation == nil {
		return errors.New(errorconstants.FoundationPersonAccessorIsRequiredForAdministratorProvisioningMessage)
	}
	foundation, closeFoundation, err := dependencies.Foundation()
	if closeFoundation != nil {
		defer closeFoundation()
	}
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
	tenantID := tenant
	addedMembership := false
	err = dependencies.UnitOfWork.Run(ctx, func(tx context.Context) error {
		if err := validateInitialTenant(tx, tenant, dependencies); err != nil {
			return err
		}
		if existing, findErr := dependencies.Accounts.FindByPersonGID(tx, personGID); findErr == nil {
			if !strings.EqualFold(existing.Email, email) {
				return errors.New(constants.PersonAlreadyHasAccountMessage)
			}
			if _, membershipErr := dependencies.Memberships.Find(tx, tenantID, existing.AccountID); membershipErr == nil {
				accountID = existing.AccountID
				addedMembership = true
				return nil
			} else if !errors.Is(membershipErr, accountmembership.ErrNotFound) {
				return membershipErr
			}
			now := time.Now().UTC()
			if err := dependencies.Memberships.Create(tx, entity.AccountMembership{
				AccountID: existing.AccountID, TenantID: tenantID, Status: string(existing.Status),
				Version: constants.InitialAccountVersion, CreatedAt: now, UpdatedAt: now,
			}); err != nil {
				return err
			}
			accountID = existing.AccountID
			addedMembership = true
			return nil
		} else if !errors.Is(findErr, accountrepo.ErrNotFound) {
			return findErr
		}

		now := time.Now().UTC()
		if err := dependencies.Accounts.Create(tx, entity.Account{AccountID: accountID, PersonGID: personGID, TenantID: &tenantID, Email: email, Status: domainconstants.Active, Version: constants.InitialAccountVersion, SearchDetails: email, CreatedAt: now, UpdatedAt: now}); err != nil {
			return err
		}
		if err := dependencies.Memberships.Create(tx, entity.AccountMembership{
			AccountID: accountID, TenantID: tenantID, Status: string(domainconstants.Active),
			Version: constants.InitialAccountVersion, CreatedAt: now, UpdatedAt: now,
		}); err != nil {
			return err
		}
		if err := dependencies.Credentials.Create(tx, entity.PasswordCredential{AccountID: accountID, PasswordHash: hash, PasswordChangedAt: now, Version: constants.InitialCredentialVersion, CreatedAt: now, UpdatedAt: now}); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf(errorconstants.BootstrapTransactionRolledBackFormat, err)
	}
	if addedMembership {
		fmt.Fprintf(output, constants.MembershipAddedNotice, accountID, tenant)
		return nil
	}
	fmt.Fprintf(output, constants.InitialAccountCreatedNotice, accountID, tenant)
	fmt.Fprintln(output, constants.NoRBACGrantsNotice)
	fmt.Fprintln(output, constants.NoPasswordOrSessionSecretNotice)
	return nil
}

func attachExistingAccount(parent context.Context, tenant, email string, createDependencies provisioncontract.DependenciesFactory, output io.Writer) error {
	email = strings.ToLower(strings.TrimSpace(email))
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || address.Name != "" || len(email) > constants.MaximumEmailBytes {
		return errors.New(errorconstants.InvalidEmailMessage)
	}
	ctx, cancel := context.WithTimeout(parent, constants.OperationTimeout)
	defer cancel()
	if createDependencies == nil {
		return coredb.ErrMissingDatabase
	}
	dependencies, cleanup, err := createDependencies(ctx)
	if cleanup != nil {
		defer cleanup()
	}
	if err != nil {
		return fmt.Errorf(errorconstants.DatabaseConnectionFailedFormat, err)
	}
	if coreutils.IsNull(dependencies.UnitOfWork) || coreutils.IsNull(dependencies.Locks) || coreutils.IsNull(dependencies.Accounts) || coreutils.IsNull(dependencies.Memberships) {
		return coredb.ErrMissingDatabase
	}
	var accountID string
	err = dependencies.UnitOfWork.Run(ctx, func(tx context.Context) error {
		if err := validateInitialTenant(tx, tenant, dependencies); err != nil {
			return err
		}
		account, err := dependencies.Accounts.FindByEmail(tx, email)
		if err != nil {
			return err
		}
		if _, err := dependencies.Memberships.Find(tx, tenant, account.AccountID); err == nil {
			accountID = account.AccountID
			return nil
		} else if !errors.Is(err, accountmembership.ErrNotFound) {
			return err
		}
		now := time.Now().UTC()
		if err := dependencies.Memberships.Create(tx, entity.AccountMembership{
			AccountID: account.AccountID, TenantID: tenant, Status: string(account.Status),
			Version: constants.InitialAccountVersion, CreatedAt: now, UpdatedAt: now,
		}); err != nil {
			return err
		}
		accountID = account.AccountID
		return nil
	})
	if err != nil {
		return fmt.Errorf(errorconstants.BootstrapTransactionRolledBackFormat, err)
	}
	fmt.Fprintf(output, constants.MembershipAddedNotice, accountID, tenant)
	return nil
}

func validateInitialTenant(ctx context.Context, tenant string, dependencies provisioncontract.Dependencies) error {
	if err := dependencies.Locks.GlobalExclusive(ctx); err != nil {
		return err
	}
	// Serializes concurrent bootstrap commands on the same PostgreSQL DB.
	if err := dependencies.Locks.BootstrapAdministrator(ctx); err != nil {
		return err
	}
	count, err := dependencies.AccountCounter.CountByTenant(ctx, tenant)
	if err != nil {
		return err
	}
	initialized, err := dependencies.Receipts.ExistsByTenant(ctx, tenant)
	if err != nil {
		return err
	}
	if initialized || count >= constants.MaximumInitialAccounts {
		return errTenantAlreadyProvisioned
	}
	count, err = dependencies.AssignmentCounter.CountByTenant(ctx, tenant)
	if err != nil {
		return err
	}
	if count != 0 {
		return errTenantHasRoleAssignments
	}
	return nil
}

func resolveFoundationPerson(ctx context.Context, client foundationaccessor.Accessor, email, first, last, personGID string) (string, error) {
	var person foundationaccessor.Person
	var err error
	if coreutils.IsNotEmpty(personGID) {
		personContext, contextErr := foundationPersonContext(ctx, foundationpersonconstants.PersonGet)
		if contextErr != nil {
			return "", contextErr
		}
		person, err = client.GetPersonByGID(personContext, foundationaccessor.GetPersonByGIDRequest{Params: foundationaccessor.PersonByGID{GID: personGID}})
	} else {
		personContext, contextErr := foundationPersonContext(ctx, foundationpersonconstants.PersonResolve)
		if contextErr != nil {
			return "", contextErr
		}
		person, err = client.ResolvePerson(personContext, foundationaccessor.ResolvePersonRequest{RequestBody: foundationaccessor.ResolvePerson{
			Email: email, Names: foundationaccessor.PersonNames{FirstName: first, LastName: last},
		}})
	}
	if err != nil {
		return "", fmt.Errorf("%s: %w", errorconstants.FoundationPersonResolutionFailedRetryAfterVerifyingThePersonRecordMessage, err)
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

// The command establishes its system execution at the call site. The Foundation
// client remains the same in-process route client used by regular composition.
func foundationPersonContext(ctx context.Context, capability string) (context.Context, error) {
	return scope.WithVerifiedExecution(ctx, scope.Execution{
		Target:        scope.Target{Level: scope.Platform},
		Capability:    capability,
		PrincipalType: scope.System,
		PrincipalID:   constants.CommandName,
	})
}
