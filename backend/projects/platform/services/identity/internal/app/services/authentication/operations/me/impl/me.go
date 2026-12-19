package impl

import (
	"context"
	"sort"

	"grovehub/libs/core/utils"
	platformsession "grovehub/libs/platform/session"
	accountdto "grovehub/services/identity/internal/app/dto/account"
	accountmapper "grovehub/services/identity/internal/app/mappers/account"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountmembership"
	me "grovehub/services/identity/internal/app/services/authentication/operations/me"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type Service struct {
	accounts    accountrepo.Reader
	memberships accountmembership.Repository
	tenantState platformsession.TenantStateLookup
	mapper      accountmapper.Mapper
}

var _ me.Operation = (*Service)(nil)

func New(accounts accountrepo.Reader, memberships accountmembership.Repository, tenantState platformsession.TenantStateLookup, mapper accountmapper.Mapper) me.Operation {
	return &Service{accounts: accounts, memberships: memberships, tenantState: tenantState, mapper: mapper}
}

func (op *Service) Execute(ctx context.Context) (accountdto.Account, error) {
	if utils.IsNull(ctx) || utils.IsNull(op) || utils.IsNull(op.accounts) || utils.IsNull(op.memberships) || op.tenantState == nil || utils.IsNull(op.mapper) {
		return accountdto.Account{}, principal.ErrAuthenticationRequired
	}

	actor, err := principal.Require(ctx)
	if err != nil {
		return accountdto.Account{}, err
	}
	account, err := op.accounts.FindByID(ctx, actor.AccountID)
	if err != nil {
		return accountdto.Account{}, err
	}
	response := op.mapper.ToResponse(account)
	memberships, err := op.memberships.ListByAccountID(ctx, actor.AccountID)
	if err != nil {
		return accountdto.Account{}, err
	}
	for _, membership := range memberships {
		if membership.Status != "ACTIVE" {
			continue
		}
		state, err := op.tenantState(ctx, membership.TenantID)
		if err != nil || !state.Active {
			continue
		}
		response.Projects = append(response.Projects, accountdto.ProjectAccess{ProjectID: state.ProjectID, TenantID: membership.TenantID})
	}
	sort.Slice(response.Projects, func(i, j int) bool {
		if response.Projects[i].ProjectID == response.Projects[j].ProjectID {
			return response.Projects[i].TenantID < response.Projects[j].TenantID
		}
		return response.Projects[i].ProjectID < response.Projects[j].ProjectID
	})
	return response, nil
}
