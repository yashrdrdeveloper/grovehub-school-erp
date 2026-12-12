package impl

import (
	"context"
	maildto "grovehub/services/integration/internal/app/providers/mailprovider/dto"
	oauthcontract "grovehub/services/integration/internal/app/services/connection/operations/oauth"

	connectiondto "grovehub/services/integration/internal/app/dto/connection"
	strategies "grovehub/services/integration/internal/app/services/connection/operations/oauth/strategies"
)

type OAuthOperation struct{ strategy strategies.Strategy }

var _ oauthcontract.Service = (*OAuthOperation)(nil)

func New(strategy strategies.Strategy) oauthcontract.Service {
	return &OAuthOperation{strategy: strategy}
}

func (operation *OAuthOperation) BeginOAuth(ctx context.Context, tenantID, id string) (connectiondto.OAuthStart, error) {
	return operation.strategy.BeginOAuth(ctx, tenantID, id)
}

func (operation *OAuthOperation) FinishOAuth(ctx context.Context, provider, code, state string) (connectiondto.OAuthCompletion, error) {
	return operation.strategy.FinishOAuth(ctx, provider, code, state)
}

func (operation *OAuthOperation) ValidProviderToken(ctx context.Context, connectionID, provider string) (maildto.OAuthToken, error) {
	return operation.strategy.ValidProviderToken(ctx, connectionID, provider)
}
