package eligibility

import (
	"context"
	"time"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	"grovehub/services/identity/internal/app/entity"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountrole"
	"grovehub/services/identity/internal/app/repository/approvalpolicy"
	"grovehub/services/identity/internal/app/repository/authority"
	authrepo "grovehub/services/identity/internal/app/repository/authorization"
	tokens "grovehub/services/identity/internal/app/repository/passwordtoken"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
)

// ProofRunner is the setup proof admission contract shared by account and authentication.
type ProofRunner interface {
	Run(ctx context.Context, secret string, purpose entity.TokenPurpose, operation func(context.Context, entity.PasswordToken) error) error
}

// ProofGuard derives the authority lock from the stored account, never
// a request tenant. Unscoped callers cannot exchange setup proofs.
type ProofGuard struct {
	accounts    accountrepo.Reader
	tokens      tokens.Repository
	locker      authority.Locker
	readiness   approvalpolicy.Readiness
	assignments accountrole.Repository
	snapshots   authrepo.Repository
}

var _ ProofRunner = (*ProofGuard)(nil)

func NewProofGuard(accounts accountrepo.Reader, tokens tokens.Repository, locker authority.Locker, readiness approvalpolicy.Readiness, assignments accountrole.Repository, snapshots authrepo.Repository) ProofRunner {
	return &ProofGuard{
		accounts: accounts, tokens: tokens,
		locker: locker, readiness: readiness, assignments: assignments, snapshots: snapshots,
	}
}

func (guard *ProofGuard) Run(ctx context.Context, secret string, purpose entity.TokenPurpose, operation func(context.Context, entity.PasswordToken) error) error {
	if utils.IsNull(ctx) || ctx.Err() != nil || utils.IsNull(guard) || utils.IsNull(guard.accounts) || utils.IsNull(guard.tokens) ||
		utils.IsNull(guard.locker) || utils.IsNull(guard.readiness) || utils.IsNull(guard.assignments) || utils.IsNull(guard.snapshots) || utils.IsNull(operation) ||
		(utils.IsNotEqual(purpose, entity.AccountSetup) && utils.IsNotEqual(purpose, entity.SetupGrant)) {
		return tokens.ErrInvalidToken
	}
	digest, err := secrets.Digest(secret, authconstants.ProofSecretBytes)
	if err != nil {
		return tokens.ErrInvalidToken
	}

	// The initial read identifies the lock only. It does not authorize or
	// consume the proof. All eligibility is rechecked inside the lock.
	initial, err := guard.tokens.Inspect(ctx, digest, purpose, time.Now().UTC())
	if err != nil || utils.IsNull(initial.AccountVersion) {
		return tokens.ErrInvalidToken
	}
	account, err := guard.accounts.FindByID(ctx, initial.AccountID)
	if err != nil || utils.IsNotEqual(account.AccountID, initial.AccountID) || utils.IsNull(account.TenantID) {
		return tokens.ErrInvalidToken
	}
	tenant := *account.TenantID
	if !guard.ownsTenant(ctx, tenant) || session.CheckTenantSession(ctx, tenant, initial.SessionGeneration) != nil {
		return tokens.ErrInvalidToken
	}
	return guard.locker.Run(ctx, tenant, func(tx context.Context) error {
		proof, err := guard.tokens.Inspect(tx, digest, purpose, time.Now().UTC())
		if err != nil || utils.IsNotEqual(proof.AccountID, initial.AccountID) || utils.IsNull(proof.AccountVersion) {
			return tokens.ErrInvalidToken
		}
		account, err := guard.accounts.FindByID(tx, proof.AccountID)
		if err != nil || utils.IsNotEqual(account.AccountID, proof.AccountID) || utils.IsNull(account.TenantID) ||
			utils.IsNotEqual(*account.TenantID, tenant) || utils.IsNotEqual(account.Version, *proof.AccountVersion) {
			return tokens.ErrInvalidToken
		}
		if !guard.ownsTenant(tx, tenant) || session.CheckTenantSession(tx, tenant, proof.SessionGeneration) != nil {
			return tokens.ErrInvalidToken
		}
		if utils.IsEqual(purpose, entity.SetupGrant) && proof.Attempts >= authconstants.MaxProofAttempts {
			return tokens.ErrAttemptsExceeded
		}
		if err := guard.readiness.Require(tx, tenant); err != nil {
			return tokens.ErrInvalidToken
		}
		if err := Require(tx, account, guard.assignments, guard.snapshots); err != nil {
			return tokens.ErrInvalidToken
		}
		return operation(tx, proof)
	})
}

func (guard *ProofGuard) ownsTenant(ctx context.Context, tenant string) bool {
	if utils.IsEmpty(tenant) {
		return false
	}
	execution, ok := scope.From(ctx)
	if !ok {
		return false
	}
	if scope.ValidateExecution(execution) != nil {
		return false
	}
	switch execution.Target.Level {
	case scope.Project:
		// ResolveTenantState requires a verified same-project workload and
		// rejects unavailable or foreign Registry ownership.
		state, err := session.ResolveTenantState(ctx, tenant)
		return err == nil && state.Active
	case scope.Tenant:
		return utils.IsEqual(execution.Target.TenantID, tenant)
	default:
		return false
	}
}
