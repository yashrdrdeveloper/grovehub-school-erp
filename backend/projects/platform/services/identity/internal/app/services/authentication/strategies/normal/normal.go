package normal

import (
	"context"
	"grovehub/libs/core/utils"

	"grovehub/services/identity/internal/app/dto/authentication"
	auth "grovehub/services/identity/internal/app/services/authentication"
	"grovehub/services/identity/internal/app/services/authentication/strategies"
	login "grovehub/services/identity/internal/app/services/authentication/strategies/normal/operations/login"
)

// @Strategy
type Strategy struct {
	login login.Operation
}

var _ strategies.LoginStrategy = (*Strategy)(nil)

func New(operation login.Operation) strategies.LoginStrategy {
	return &Strategy{login: operation}
}

func (strategy *Strategy) Login(ctx context.Context, input authentication.Login, userAgent string) (auth.SessionResult, error) {
	if utils.IsNull(ctx) || utils.IsNull(strategy) || utils.IsNull(strategy.login) {
		return auth.SessionResult{}, auth.ErrInvalidCredentials
	}
	return strategy.login.Execute(ctx, input, userAgent)
}
