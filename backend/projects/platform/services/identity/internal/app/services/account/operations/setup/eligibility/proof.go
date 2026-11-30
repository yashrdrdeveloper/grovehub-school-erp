package eligibility

import (
	"context"
	"time"

	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	"grovehub/services/identity/internal/app/entity"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountrole"
	authrepo "grovehub/services/identity/internal/app/repository/authorization"
	"grovehub/services/identity/internal/app/repository/authority"
	tokens "grovehub/services/identity/internal/app/repository/passwordtoken"
	"grovehub/services/identity/internal/app/repository/rbacmigration"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
)

// ProofGuard derives the authority lock from the stored account, never
// a request tenant. The static limit applies only to the old unscoped
// gateway path until that gateway is replaced.
type ProofGuard struct {
	legacyTenant string
	accounts     accountrepo.Reader
	tokens       tokens.Repository
	locker       authority.Locker
	readiness    rbacmigration.Readiness
	assignments  accountrole.Repository
	snapshots    authrepo.Repository
}

func NewProofGuard(legacyTenant string, accounts accountrepo.Reader, tokens tokens.Repository, locker authority.Locker, readiness rbacmigration.Readiness, assignments accountrole.Repository, snapshots authrepo.Repository) *ProofGuard {
	return &ProofGuard{
		legacyTenant: legacyTenant, accounts: accounts, tokens: tokens,
		locker: locker, readiness: readiness, assignments: assignments, snapshots: snapshots,
	}
}

func (guard *ProofGuard) Run(ctx context.Context, secret string, purpose entity.TokenPurpose, operation func(context.Context, entity.PasswordToken) error) error {
	if ctx == nil || ctx.Err() != nil || guard == nil || guard.accounts == nil || guard.tokens == nil ||
		guard.locker == nil || guard.readiness == nil || operation == nil ||
		(purpose != entity.AccountSetup && purpose != entity.SetupGrant) {
		return tokens.ErrInvalidToken
	}
	digest, err := secrets.Digest(secret, 32)
	if err != nil {
		return tokens.ErrInvalidToken
	}

	// The initial read identifies the lock only. It does not authorize or
	// consume the proof. All eligibility is rechecked inside the lock.
	initial, err := guard.tokens.Inspect(ctx, digest, purpose, time.Now().UTC())
	if err != nil || initial.AccountVersion == nil {
		return tokens.ErrInvalidToken
	}
	account, err := guard.accounts.FindByID(ctx, initial.AccountID)
	if err != nil || account.AccountID != initial.AccountID || account.TenantID == nil {
		return tokens.ErrInvalidToken
	}
	tenant := *account.TenantID
	if !guard.ownsTenant(ctx, tenant) || session.CheckTenantSession(ctx, tenant, initial.SessionGeneration) != nil {
		return tokens.ErrInvalidToken
	}
	return guard.locker.Run(ctx, tenant, func(tx context.Context) error {
		proof, err := guard.tokens.Inspect(tx, digest, purpose, time.Now().UTC())
		if err != nil || proof.AccountID != initial.AccountID || proof.AccountVersion == nil {
			return tokens.ErrInvalidToken
		}
		account, err := guard.accounts.FindByID(tx, proof.AccountID)
		if err != nil || account.AccountID != proof.AccountID || account.TenantID == nil ||
			*account.TenantID != tenant || account.Version != *proof.AccountVersion {
			return tokens.ErrInvalidToken
		}
		if !guard.ownsTenant(tx, tenant) || session.CheckTenantSession(tx, tenant, proof.SessionGeneration) != nil {
			return tokens.ErrInvalidToken
		}
		if purpose == entity.SetupGrant && proof.Attempts >= 2 {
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
	if tenant == "" {
		return false
	}
	execution, ok := scope.From(ctx)
	if !ok {
		return guard.legacyTenant != "" && guard.legacyTenant == tenant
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
		return execution.Target.TenantID == tenant
	default:
		return false
	}
}
