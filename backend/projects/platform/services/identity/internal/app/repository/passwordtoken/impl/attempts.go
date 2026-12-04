package impl

import (
	"context"
	"time"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	"grovehub/services/identity/internal/app/entity"
	tokenrepo "grovehub/services/identity/internal/app/repository/passwordtoken"
	queries "grovehub/services/identity/internal/app/repository/passwordtoken/constants"
)

// ReserveSetupAttempt commits outside the setup unit of work. A failed password
// update must not roll back this counter, or retries would be unlimited.
func (repository *Repository) ReserveSetupAttempt(ctx context.Context, hash string, now time.Time) error {
	if !repository.available(ctx) {
		return coredatabase.ErrMissingDatabase
	}

	result := repository.db.WithContext(ctx).Exec(queries.ReserveSetupAttempt, hash, entity.SetupGrant, now, authconstants.MaxProofAttempts)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return tokenrepo.ErrAttemptsExceeded
	}
	return nil
}

// ReserveResetAttempt persists the attempt before the credential transaction.
// Failed password replacement must not restore the attempt budget.
func (repository *Repository) ReserveResetAttempt(ctx context.Context, hash string, now time.Time) error {
	if !repository.available(ctx) {
		return coredatabase.ErrMissingDatabase
	}

	result := repository.db.WithContext(ctx).Exec(queries.ReserveResetAttempt, hash, entity.ResetGrant, now, authconstants.MaxProofAttempts)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 1 {
		return nil
	}
	proof, err := repository.Inspect(ctx, hash, entity.ResetGrant, time.Now().UTC())
	if err != nil {
		return err
	}
	if utils.IsNull(proof.AccountVersion) {
		return tokenrepo.ErrInvalidToken
	}
	if proof.Attempts >= authconstants.MaxProofAttempts {
		return tokenrepo.ErrResetAttemptsExceeded
	}
	return tokenrepo.ErrInvalidToken
}
