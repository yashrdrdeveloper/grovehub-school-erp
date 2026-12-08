package helpers

import (
	"context"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	"time"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/session"
	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	"grovehub/services/identity/internal/app/entity"
	repo "grovehub/services/identity/internal/app/repository/account"
	tokens "grovehub/services/identity/internal/app/repository/passwordtoken"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
)

// AdmitProof identifies the tenant and validates the grant before attempt reservation.
// The caller must recheck authorization and eligibility under the tenant lock.
func AdmitProof(ctx context.Context, accounts repo.Reader, proofs tokens.Repository, grant string) (string, entity.PasswordToken, string, error) {
	digest, err := secrets.Digest(grant, authconstants.ProofSecretBytes)
	if err != nil {
		return "", entity.PasswordToken{}, "", tokens.ErrInvalidToken
	}
	proof, err := proofs.Inspect(ctx, digest, authconstants.SetupGrant, time.Now().UTC())
	if err != nil {
		return "", entity.PasswordToken{}, "", err
	}
	if utils.IsNull(proof.AccountVersion) {
		return "", entity.PasswordToken{}, "", tokens.ErrInvalidToken
	}
	initial, err := accounts.FindByID(ctx, proof.AccountID)
	if err != nil || utils.IsNotEqual(initial.AccountID, proof.AccountID) || utils.IsNull(initial.TenantID) || utils.IsEmpty(*initial.TenantID) || utils.IsNotEqual(initial.Status, domainconstants.PendingSetup) || utils.IsNotEqual(initial.Version, *proof.AccountVersion) {
		return "", entity.PasswordToken{}, "", tokens.ErrInvalidToken
	}
	tenantID := *initial.TenantID
	if session.CheckTenantSession(ctx, tenantID, proof.SessionGeneration) != nil {
		return "", entity.PasswordToken{}, "", tokens.ErrInvalidToken
	}
	return digest, proof, tenantID, nil
}

// ValidateLockedAccount rechecks account binding and session generation in the authority transaction.
func ValidateLockedAccount(ctx context.Context, current entity.Account, proof entity.PasswordToken, tenantID string) error {
	if utils.IsNull(proof.AccountVersion) || utils.IsNotEqual(current.AccountID, proof.AccountID) || utils.IsNull(current.TenantID) || utils.IsNotEqual(*current.TenantID, tenantID) || utils.IsNotEqual(current.Version, *proof.AccountVersion) {
		return tokens.ErrInvalidToken
	}
	if session.CheckTenantSession(ctx, tenantID, proof.SessionGeneration) != nil {
		return tokens.ErrInvalidToken
	}
	return nil
}
