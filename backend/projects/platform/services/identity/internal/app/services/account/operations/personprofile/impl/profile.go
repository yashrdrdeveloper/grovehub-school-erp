package impl

import (
	"context"

	"github.com/google/uuid"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/session"
	foundation "grovehub/services/identity/internal/app/accessor/foundation"
	dto "grovehub/services/identity/internal/app/dto/account"
	repo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/services/account/operations/personprofile"
	"grovehub/services/identity/internal/app/services/authorization"
	routepolicyconstants "grovehub/services/identity/internal/app/services/security/operations/routepolicy/constants"
)

type Operation struct {
	accounts personprofile.AccountReader
	persons  personprofile.PersonReader
	policy   personprofile.Policy
}

var _ personprofile.Operation = (*Operation)(nil)

func New(accounts personprofile.AccountReader, persons personprofile.PersonReader, policy personprofile.Policy) personprofile.Operation {
	return &Operation{accounts: accounts, persons: persons, policy: policy}
}

func (o *Operation) Execute(ctx context.Context, id string) (dto.PersonProfile, error) {
	if utils.IsNull(ctx) || utils.IsNull(o) || utils.IsNull(o.accounts) || utils.IsNull(o.persons) || utils.IsNull(o.policy) {
		return dto.PersonProfile{}, authorization.ErrUnavailable
	}
	if err := o.policy.Authorize(ctx, routepolicyconstants.AccountPerson); err != nil {
		return dto.PersonProfile{}, err
	}
	actor, ok := session.PrincipalFrom(ctx)
	if !ok || utils.IsEmpty(actor.TenantID) {
		return dto.PersonProfile{}, authorization.ErrForbidden
	}
	parsed, err := uuid.Parse(id)
	if err != nil || utils.IsEqual(parsed, uuid.Nil) || utils.IsNotEqual(parsed.String(), id) {
		return dto.PersonProfile{}, repo.ErrNotFound
	}
	// The production reader is the guarded account service: it derives the
	// tenant from the verified principal and denies a foreign account before
	// invoking Foundation. The caller never supplies a global person ID.
	account, err := o.accounts.Get(ctx, id)
	if err != nil {
		return dto.PersonProfile{}, err
	}
	if utils.IsNotEqual(account.AccountID, id) {
		return dto.PersonProfile{}, repo.ErrNotFound
	}
	gid, err := uuid.Parse(account.PersonGID)
	if err != nil || utils.IsEqual(gid, uuid.Nil) || utils.IsNotEqual(gid.String(), account.PersonGID) {
		return dto.PersonProfile{}, repo.ErrNotFound
	}
	result, err := o.persons.GetPersonByGID(ctx, foundation.GetPersonByGIDRequest{Params: foundation.PersonByGID{GID: account.PersonGID}})
	if err != nil {
		return dto.PersonProfile{}, authorization.ErrUnavailable
	}
	if utils.IsNotEqual(result.GID, account.PersonGID) {
		return dto.PersonProfile{}, repo.ErrNotFound
	}
	// Recheck configured authorization after the cross-module call, and expose
	// only the fields required for displaying the account holder's name.
	if err := o.policy.Authorize(ctx, routepolicyconstants.AccountPerson); err != nil {
		return dto.PersonProfile{}, err
	}
	return dto.PersonProfile{PersonGID: result.GID, FirstName: result.FirstName, MiddleName: result.MiddleName, LastName: result.LastName}, nil
}
