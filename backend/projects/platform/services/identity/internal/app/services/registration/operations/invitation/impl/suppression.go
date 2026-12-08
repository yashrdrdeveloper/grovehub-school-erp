package impl

import (
	"context"
	"errors"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	"net/url"
	"time"

	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authentication"

	dto "grovehub/services/identity/internal/app/dto/invitation"
	"grovehub/services/identity/internal/app/entity"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountrole"
	tokenrepo "grovehub/services/identity/internal/app/repository/passwordtoken"
	"grovehub/services/identity/internal/app/services/account/operations/setup/eligibility"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
	invitationcontract "grovehub/services/identity/internal/app/services/registration/operations/invitation"
	"grovehub/services/identity/internal/app/services/registration/operations/invitation/helpers"
)

func (worker *Worker) suppressionReason(ctx context.Context, tenant string, invitation entity.Invitation, data dto.Content) (string, error) {
	account, err := worker.accounts.FindByID(ctx, invitation.AccountID)
	if errors.Is(err, accountrepo.ErrNotFound) {
		return authconstants.AccountIneligible, nil
	}
	if err != nil {
		return "", err
	}
	if utils.IsNull(account.TenantID) || utils.IsNotEqual(*account.TenantID, tenant) || utils.IsNotEqual(account.Email, invitation.Email) {
		return authconstants.AccountIneligible, nil
	}
	purpose := authconstants.TokenPurpose(invitation.Purpose)
	if utils.IsNotEqual(purpose, authconstants.AccountSetup) && utils.IsNotEqual(purpose, authconstants.PasswordReset) {
		return authconstants.InvalidProof, nil
	}
	link, err := url.Parse(data.URL)
	if err != nil {
		return authconstants.InvalidProof, nil
	}
	query, err := url.ParseQuery(link.Fragment)
	if err != nil {
		return authconstants.InvalidProof, nil
	}
	hash, err := secrets.Digest(query.Get(authconstants.ProofFragment), authconstants.ProofSecretBytes)
	if err != nil {
		return authconstants.InvalidProof, nil
	}
	proof, err := worker.tokens.Inspect(ctx, hash, purpose, time.Now().UTC())
	if errors.Is(err, tokenrepo.ErrInvalidToken) {
		return authconstants.InvalidProof, nil
	}
	if err != nil {
		return "", err
	}
	if utils.IsNotEqual(proof.AccountID, account.AccountID) {
		return authconstants.InvalidProof, nil
	}
	if utils.IsNull(worker.tenantState) {
		return "", invitationcontract.ErrTenantStateUnavailable
	}
	state, err := worker.tenantState(ctx, tenant)
	reason, err := helpers.TenantDeliveryDecision(state, err, proof.SessionGeneration)
	if err == nil && utils.IsEmpty(reason) && utils.IsEmpty(state.ProjectID) {
		return "", invitationcontract.ErrTenantOwnershipUnavailable
	}
	if err != nil || utils.IsNotEmpty(reason) {
		return reason, err
	}
	if utils.IsEqual(purpose, authconstants.PasswordReset) {
		if utils.IsNotEqual(account.Status, domainconstants.Active) || utils.IsNull(proof.AccountVersion) || utils.IsNotEqual(*proof.AccountVersion, account.Version) {
			return authconstants.AccountIneligible, nil
		}
		return "", nil
	}
	if utils.IsNotEqual(account.Status, domainconstants.PendingSetup) || utils.IsNull(proof.AccountVersion) || utils.IsNotEqual(*proof.AccountVersion, account.Version) {
		return authconstants.AccountIneligible, nil
	}
	if err := eligibility.Require(ctx, account, worker.assignments, worker.snapshots); err != nil {
		if errors.Is(err, accountrole.ErrIneligible) {
			return authconstants.AccountIneligible, nil
		}
		return "", err
	}
	return "", nil
}
