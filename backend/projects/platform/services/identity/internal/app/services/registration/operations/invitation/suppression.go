package invitation

import (
	"context"
	"errors"
	"net/url"
	"time"

	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	constants "grovehub/services/identity/internal/app/constants/invitation"
	dto "grovehub/services/identity/internal/app/dto/invitation"
	"grovehub/services/identity/internal/app/entity"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountrole"
	tokenrepo "grovehub/services/identity/internal/app/repository/passwordtoken"
	"grovehub/services/identity/internal/app/services/account/operations/setup/eligibility"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
)

func (worker *Worker) suppressionReason(ctx context.Context, tenant string, invitation entity.Invitation, data dto.Content) (string, error) {
	account, err := worker.accounts.FindByID(ctx, invitation.AccountID)
	if errors.Is(err, accountrepo.ErrNotFound) {
		return constants.AccountIneligible, nil
	}
	if err != nil {
		return "", err
	}
	if utils.IsNull(account.TenantID) || *account.TenantID != tenant || account.Email != invitation.Email {
		return constants.AccountIneligible, nil
	}
	purpose := entity.TokenPurpose(invitation.Purpose)
	if purpose != entity.AccountSetup && purpose != entity.PasswordReset {
		return constants.InvalidProof, nil
	}
	link, err := url.Parse(data.URL)
	if err != nil {
		return constants.InvalidProof, nil
	}
	query, err := url.ParseQuery(link.Fragment)
	if err != nil {
		return constants.InvalidProof, nil
	}
	hash, err := secrets.Digest(query.Get(constants.ProofFragment), authconstants.ProofSecretBytes)
	if err != nil {
		return constants.InvalidProof, nil
	}
	proof, err := worker.tokens.Inspect(ctx, hash, purpose, time.Now().UTC())
	if errors.Is(err, tokenrepo.ErrInvalidToken) {
		return constants.InvalidProof, nil
	}
	if err != nil {
		return "", err
	}
	if proof.AccountID != account.AccountID {
		return constants.InvalidProof, nil
	}
	if utils.IsNull(worker.tenantState) {
		return "", errors.New("tenant state resolver unavailable")
	}
	state, err := worker.tenantState(ctx, tenant)
	reason, err := TenantDeliveryDecision(state, err, proof.SessionGeneration)
	if err == nil && reason == "" && state.ProjectID == "" {
		return "", errors.New("tenant project ownership unavailable")
	}
	if err != nil || reason != "" {
		return reason, err
	}
	if purpose == entity.PasswordReset {
		if account.Status != entity.Active || utils.IsNull(proof.AccountVersion) || *proof.AccountVersion != account.Version {
			return constants.AccountIneligible, nil
		}
		return "", nil
	}
	if account.Status != entity.PendingSetup || utils.IsNull(proof.AccountVersion) || *proof.AccountVersion != account.Version {
		return constants.AccountIneligible, nil
	}
	if err := eligibility.Require(ctx, account, worker.assignments, worker.snapshots); err != nil {
		if errors.Is(err, accountrole.ErrIneligible) {
			return constants.AccountIneligible, nil
		}
		return "", err
	}
	return "", nil
}
