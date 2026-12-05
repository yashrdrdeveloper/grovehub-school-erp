package impl

import (
	"context"
	"strings"
	"time"

	corepipeline "grovehub/libs/core/pipeline"
	coresearch "grovehub/libs/core/search"
	"grovehub/libs/core/utils"
	searchfield "grovehub/services/identity/internal/app/constants/search"
	accountdto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/entity"
	mapper "grovehub/services/identity/internal/app/mappers/account"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/services/account/operations/search/flows"
	strategies "grovehub/services/identity/internal/app/services/account/operations/search/strategies"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/principal"
	validator "grovehub/services/identity/internal/app/validators/account"
)

// @Strategy
type Search struct {
	accounts  accountrepo.Reader
	mapper    mapper.Mapper
	validator validator.Validator
}

var _ strategies.SearchStrategy = (*Search)(nil)

func New(accounts accountrepo.Reader, accountMapper mapper.Mapper, accountValidator validator.Validator) strategies.SearchStrategy {
	return &Search{accounts: accounts, mapper: accountMapper, validator: accountValidator}
}

func (strategy *Search) Prepare(ctx context.Context, state *flows.Search) corepipeline.Outcome[coresearch.Result[accountdto.Account]] {
	if utils.IsNull(ctx) || utils.IsNull(strategy) || utils.IsNull(state) || utils.IsNull(strategy.validator) {
		return corepipeline.Fail[coresearch.Result[accountdto.Account]](authorization.ErrUnavailable)
	}

	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return corepipeline.Fail[coresearch.Result[accountdto.Account]](err)
	}
	query, err := strategy.validator.Search(state.Request)
	if err != nil {
		return corepipeline.Fail[coresearch.Result[accountdto.Account]](err)
	}
	state.TenantID = actor.TenantID
	state.Query = query
	return corepipeline.Next[coresearch.Result[accountdto.Account]]()
}

func (strategy *Search) Query(ctx context.Context, state *flows.Search) corepipeline.Outcome[coresearch.Result[accountdto.Account]] {
	if utils.IsNull(ctx) || utils.IsNull(strategy) || utils.IsNull(state) || utils.IsNull(strategy.accounts) {
		return corepipeline.Fail[coresearch.Result[accountdto.Account]](authorization.ErrUnavailable)
	}

	result, err := strategy.accounts.Search(ctx, state.TenantID, state.Query)
	if err != nil {
		return corepipeline.Fail[coresearch.Result[accountdto.Account]](err)
	}
	state.Accounts = result
	return corepipeline.Next[coresearch.Result[accountdto.Account]]()
}

func (strategy *Search) Hydrate(ctx context.Context, state *flows.Search) corepipeline.Outcome[coresearch.Result[accountdto.Account]] {
	if utils.IsNull(ctx) || utils.IsNull(strategy) || utils.IsNull(state) || utils.IsNull(strategy.mapper) {
		return corepipeline.Fail[coresearch.Result[accountdto.Account]](authorization.ErrUnavailable)
	}

	result := coresearch.Result[accountdto.Account]{Items: make([]accountdto.Account, 0, len(state.Accounts.Items))}
	for _, account := range state.Accounts.Items {
		result.Items = append(result.Items, strategy.mapper.ToResponse(account))
	}
	result.PageInfo = coresearch.NewPageResponse(state.Query, state.Accounts)

	if state.Accounts.HasNext && len(state.Accounts.Items) > 0 {
		last := state.Accounts.Items[len(state.Accounts.Items)-1]
		payload := coresearch.CursorPayload{
			Field:      state.Query.Sort.Field,
			Direction:  state.Query.Sort.Direction,
			Value:      accountSortValue(last, state.Query.Sort.Field),
			CursorId:   last.AccountID,
			PageNumber: coresearch.NextPageNumber(state.Request.PageInfo, state.Query.PageNumber),
			RowSize:    state.Query.Limit,
		}
		if payload.PageNumber == 0 {
			payload.RowSize = 0
		}
		for _, rule := range state.Query.SecondarySorts {
			payload.SecondarySorts = append(payload.SecondarySorts, coresearch.Sort{Field: rule.Field, Direction: rule.Direction})
			payload.SecondaryValues = append(payload.SecondaryValues, accountSortValue(last, rule.Field))
		}
		cursor, err := coresearch.EncodeCursor(payload)
		if err != nil {
			return corepipeline.Fail[coresearch.Result[accountdto.Account]](err)
		}
		result.PageInfo.NextCursor = cursor
	}
	return corepipeline.Return(result, false)
}

func accountSortValue(account entity.Account, field string) string {
	switch field {
	case searchfield.AccountID:
		return account.AccountID
	case searchfield.UpdatedAt:
		return account.UpdatedAt.UTC().Format(time.RFC3339Nano)
	case searchfield.Status:
		return string(account.Status)
	case searchfield.Username:
		if account.Username != nil {
			return strings.ToLower(*account.Username)
		}
		return ""
	default:
		return account.CreatedAt.UTC().Format(time.RFC3339Nano)
	}
}
