package impl

import (
	"context"

	coresearch "grovehub/libs/core/search"
	"grovehub/libs/core/utils"
	dto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/services/account"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/operations/routepolicy"
)

// Guarded protects the same account operations for in-process callers as for
// browser callers. Public setup operations retain their separate grant checks.
type Guarded struct {
	service account.Service
	policy  routepolicy.Authorizer
}

var _ account.Service = (*Guarded)(nil)

func NewGuarded(service account.Service, policy routepolicy.Authorizer) account.Service {
	return &Guarded{service: service, policy: policy}
}

func (service *Guarded) Create(ctx context.Context, request dto.Create, key string) (dto.CreateResult, error) {
	if err := service.authorize(ctx, routepolicy.AccountCreate); err != nil {
		return dto.CreateResult{}, err
	}
	return service.service.Create(ctx, request, key)
}

func (service *Guarded) Search(ctx context.Context, request coresearch.Request) (coresearch.Result[dto.Account], error) {
	if err := service.authorize(ctx, routepolicy.AccountSearch); err != nil {
		return coresearch.Result[dto.Account]{}, err
	}
	return service.service.Search(ctx, request)
}

func (service *Guarded) Get(ctx context.Context, id string) (dto.Account, error) {
	if err := service.authorize(ctx, routepolicy.AccountGet); err != nil {
		return dto.Account{}, err
	}
	return service.service.Get(ctx, id)
}

func (service *Guarded) Update(ctx context.Context, id string, request dto.Update) (dto.Account, error) {
	if err := service.authorize(ctx, routepolicy.AccountUpdate); err != nil {
		return dto.Account{}, err
	}
	return service.service.Update(ctx, id, request)
}

func (service *Guarded) Transition(ctx context.Context, id string, action string) (dto.Account, error) {
	if err := service.authorize(ctx, routepolicy.AccountUpdate+"/"+action); err != nil {
		return dto.Account{}, err
	}
	return service.service.Transition(ctx, id, action)
}

func (service *Guarded) Resend(ctx context.Context, id string) error {
	if err := service.authorize(ctx, routepolicy.AccountResend); err != nil {
		return err
	}
	return service.service.Resend(ctx, id)
}

func (service *Guarded) authorize(ctx context.Context, pattern string) error {
	if utils.IsNull(service.policy) || utils.IsNull(service.service) {
		return authorization.ErrUnavailable
	}
	return service.policy.Authorize(ctx, pattern)
}

// Setup and SetupStatus use the separate public proof boundary in the account service.
func (service *Guarded) Setup(ctx context.Context, grant string, request dto.Setup) (dto.SetupResult, error) {
	if utils.IsNull(service.service) {
		return dto.SetupResult{}, authorization.ErrUnavailable
	}
	return service.service.Setup(ctx, grant, request)
}

func (service *Guarded) SetupStatus(ctx context.Context, grant string) (dto.SetupStatusResult, error) {
	if utils.IsNull(service.service) {
		return dto.SetupStatusResult{}, authorization.ErrUnavailable
	}
	return service.service.SetupStatus(ctx, grant)
}
