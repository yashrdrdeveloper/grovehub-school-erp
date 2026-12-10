package helpers

import (
	"errors"

	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/platform/scope"
	platformsession "grovehub/libs/platform/session"
	definitions "grovehub/services/identity/internal/app/constants/error"
	constants "grovehub/services/identity/internal/app/controller/constants"
	apperrors "grovehub/services/identity/internal/app/errors"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	accountrole "grovehub/services/identity/internal/app/repository/accountrole"
	"grovehub/services/identity/internal/app/services/approvalpolicy"
	approvalrepo "grovehub/services/identity/internal/app/repository/approvalrequest"
	credentialrepo "grovehub/services/identity/internal/app/repository/passwordcredential"
	tokenrepo "grovehub/services/identity/internal/app/repository/passwordtoken"
	"grovehub/services/identity/internal/app/services/rbacprovision"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	sessionrepo "grovehub/services/identity/internal/app/repository/session"
	"grovehub/services/identity/internal/app/services/account"
	"grovehub/services/identity/internal/app/services/approval/operations/state"
	auth "grovehub/services/identity/internal/app/services/authentication"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	"grovehub/services/identity/internal/app/services/authorization/operations/delegation"
	authrepo "grovehub/services/identity/internal/app/services/authorization/readmodel"
	credential "grovehub/services/identity/internal/app/services/credential"
	"grovehub/services/identity/internal/app/services/registration/operations/invitation"
	"grovehub/services/identity/internal/app/services/registration/operations/register"
	"grovehub/services/identity/internal/app/services/security"
	principal "grovehub/services/identity/internal/app/services/security/principal"
	accountvalidation "grovehub/services/identity/internal/app/validators/account/constants"
)

// Map translates domain failures into a stable, safe HTTP error envelope.
// Unknown failures are internal errors; never infer HTTP status from error text.
func Map(err error) error {
	if err == nil {
		return nil
	}

	var app *coreerrors.Error
	if errors.As(err, &app) {
		return err
	}

	switch {
	case errors.Is(err, state.ErrExpired):
		return coreerrors.NewError(definitions.ApprovalExpired)
	case errors.Is(err, approvalrepo.ErrPolicy), errors.Is(err, approvalpolicy.ErrReviewers):
		return coreerrors.NewError(definitions.ApprovalPolicyUnavailable)
	case errors.Is(err, state.ErrVersion), errors.Is(err, state.ErrInvalid):
		return coreerrors.NewError(definitions.ApprovalStateConflict)
	case errors.Is(err, authority.ErrLastAdministrator):
		return coreerrors.NewError(definitions.ApprovalLastAdministrator)
	case errors.Is(err, authority.ErrBootstrapRequired), errors.Is(err, approvalpolicy.ErrNotReady), errors.Is(err, rbacprovision.ErrNotReady), errors.Is(err, rolerepo.ErrAssigned), errors.Is(err, rolerepo.ErrLiveRole), errors.Is(err, rolerepo.ErrNotReady), errors.Is(err, rolerepo.ErrInvalidTransition):
		return coreerrors.NewError(definitions.RBACConflict)
	case errors.Is(err, state.ErrForbidden), errors.Is(err, authorization.ErrForbidden), errors.Is(err, scope.ErrDenied), errors.Is(err, platformsession.ErrTenantDenied):
		return coreerrors.NewError(definitions.Forbidden)
	case errors.Is(err, authorization.ErrUnavailable), errors.Is(err, credential.ErrUnavailable), errors.Is(err, security.ErrVerifierUnavailable):
		return coreerrors.NewError(definitions.Unavailable)
	case errors.Is(err, rolerepo.ErrNotFound), errors.Is(err, approvalrepo.ErrNotFound), errors.Is(err, accountrole.ErrNotFound):
		return coreerrors.NewError(definitions.RBACNotFound)
	case errors.Is(err, rolerepo.ErrConflict), errors.Is(err, rolerepo.ErrVersionConflict), errors.Is(err, approvalrepo.ErrConflict), errors.Is(err, accountrole.ErrVersionConflict), errors.Is(err, accountrole.ErrIneligible):
		return coreerrors.NewError(definitions.RBACConflict)
	case errors.Is(err, rolerepo.ErrInvalidDraft), errors.Is(err, apperrors.ErrInvalidRoleDraft), errors.Is(err, apperrors.ErrInvalidRoleID), errors.Is(err, apperrors.ErrInvalidRoleVersion), errors.Is(err, apperrors.ErrInvalidRoleSearch), errors.Is(err, approvalrepo.ErrInvalid), errors.Is(err, accountrole.ErrInvalidAssignment), errors.Is(err, delegation.ErrInvalidSet):
		return coreerrors.NewError(definitions.InvalidRequest)
	case errors.Is(err, accountvalidation.ErrInvalidUsername):
		return coreerrors.NewErrorWithMetadata(definitions.InvalidRequest, map[string]any{constants.ErrorMetadataFieldKey: constants.InvalidUsernameField})
	case errors.Is(err, accountvalidation.ErrInvalidEmail), errors.Is(err, accountvalidation.ErrInvalidPhone), errors.Is(err, accountvalidation.ErrInvalidRegistration), errors.Is(err, accountvalidation.ErrInvalidSearch), errors.Is(err, accountvalidation.ErrInvalidPrimaryRole), errors.Is(err, accountvalidation.ErrInvalidSecondaryRoles), errors.Is(err, accountvalidation.ErrDuplicateSecondaryRole), errors.Is(err, rolerepo.ErrScopeRequired), errors.Is(err, accountrole.ErrScopeRequired):
		return coreerrors.NewError(definitions.InvalidRequest)
	case errors.Is(err, accountrepo.ErrNotFound):
		return coreerrors.NewError(definitions.NotFound)
	case errors.Is(err, accountrepo.ErrConflict), errors.Is(err, accountrepo.ErrVersionConflict):
		return coreerrors.NewErrorWithMetadata(definitions.Conflict, map[string]any{constants.ConflictResourceKey: constants.AccountResource})
	case errors.Is(err, tokenrepo.ErrResetAttemptsExceeded):
		return coreerrors.NewError(definitions.ResetAttemptsExceeded)
	case errors.Is(err, tokenrepo.ErrAttemptsExceeded):
		return coreerrors.NewError(definitions.SetupAttemptsExceeded)
	case errors.Is(err, sessionrepo.ErrInvalidSession), errors.Is(err, tokenrepo.ErrInvalidToken), errors.Is(err, auth.ErrInvalidProofPurpose), errors.Is(err, auth.ErrInvalidProof), errors.Is(err, auth.ErrExpiredProof), errors.Is(err, auth.ErrInvalidResetGrant):
		return coreerrors.NewError(definitions.InvalidToken)
	case errors.Is(err, auth.ErrInvalidCredentials), errors.Is(err, auth.ErrInvalidRefreshToken):
		return coreerrors.NewError(definitions.InvalidCredentials)
	case errors.Is(err, auth.ErrInvalidSecretSize), errors.Is(err, credential.ErrInvalidPasswordHash), errors.Is(err, authrepo.ErrInvalidSnapshot):
		return coreerrors.NewError(definitions.Internal)
	case errors.Is(err, invitation.ErrDependenciesUnavailable), errors.Is(err, invitation.ErrEncryptionUnavailable), errors.Is(err, invitation.ErrWorkerUnavailable), errors.Is(err, invitation.ErrTenantStateUnavailable), errors.Is(err, invitation.ErrTenantOwnershipUnavailable), errors.Is(err, invitation.ErrInvalidTrustedURL):
		return coreerrors.NewError(definitions.Internal)
	case errors.Is(err, invitation.ErrAccountScopeRequired), errors.Is(err, invitation.ErrInvalidPurpose), errors.Is(err, invitation.ErrInvalidAccountState):
		return coreerrors.NewError(definitions.InvalidRequest)
	case errors.Is(err, scope.ErrInvalid), errors.Is(err, approvalpolicy.ErrInvalid), errors.Is(err, auth.ErrInvalidCredentialEncoding), errors.Is(err, authority.ErrScopeRequired), errors.Is(err, authrepo.ErrScopeRequired):
		return coreerrors.NewError(definitions.InvalidRequest)
	case errors.Is(err, auth.ErrInvalidAccountStatus), errors.Is(err, auth.ErrInvalidSessionID), errors.Is(err, credential.ErrInvalidPasswordLength):
		return coreerrors.NewError(definitions.InvalidRequest)
	case errors.Is(err, credential.ErrAlreadyConfigured), errors.Is(err, credentialrepo.ErrVersionConflict), errors.Is(err, account.ErrInvalidStatusTransition), errors.Is(err, approvalpolicy.ErrConflict):
		return coreerrors.NewError(definitions.Conflict)
	case errors.Is(err, register.ErrAmbiguousPerson), errors.Is(err, register.ErrContactMismatch):
		return coreerrors.NewError(definitions.Internal)
	case errors.Is(err, principal.ErrAuthenticationRequired), errors.Is(err, security.ErrInvalidSession), errors.Is(err, security.ErrInvalidAccess), errors.Is(err, security.ErrDelegatedSession), errors.Is(err, security.ErrInactiveAccount):
		return coreerrors.NewError(definitions.Unauthorized)
	case errors.Is(err, principal.ErrTenantForbidden), errors.Is(err, principal.ErrAdminForbidden), errors.Is(err, principal.ErrRecentAuthenticationRequired):
		return coreerrors.NewError(definitions.Forbidden)
	}

	return coreerrors.NewError(definitions.Internal)
}
