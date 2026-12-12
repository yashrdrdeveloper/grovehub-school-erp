package oauth

import (
	"context"
	connectiondto "grovehub/services/integration/internal/app/dto/connection"
	maildto "grovehub/services/integration/internal/app/providers/mailprovider/dto"
)

type TokenProvider interface {
	ValidProviderToken(context.Context, string, string) (maildto.OAuthToken, error)
}

type OAuthOperation interface {
	BeginOAuth(context.Context, string, string) (connectiondto.OAuthStart, error)
	FinishOAuth(context.Context, string, string, string) (connectiondto.OAuthCompletion, error)
}

type Service interface {
	OAuthOperation
	TokenProvider
}
