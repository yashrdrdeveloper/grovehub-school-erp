package impl

import (
	"context"

	coresearch "grovehub/libs/core/search"
	"grovehub/libs/core/utils"

	dto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/services/account"
	accountcreate "grovehub/services/identity/internal/app/services/account/operations/create"
	accountresend "grovehub/services/identity/internal/app/services/account/operations/resend"
	"grovehub/services/identity/internal/app/services/account/operations/setup"
	"grovehub/services/identity/internal/app/services/account/operations/setupstatus"
	"grovehub/services/identity/internal/app/services/account/operations/update"
	"grovehub/services/identity/internal/app/services/authorization"
)

// @Service
type AccountService struct {
	account.Reader
	create accountcreate.Operation
	resend accountresend.Operation
	setup  setup.Operation
	status setupstatus.Operation
	update update.Operation
}

var _ account.Service = (*AccountService)(nil)

type Operations struct {
	Reader      account.Reader
	Create      accountcreate.Operation
	Resend      accountresend.Operation
	Setup       setup.Operation
	SetupStatus setupstatus.Operation
	Update      update.Operation
}

func NewService(input Operations) account.Service {
	return &AccountService{
		Reader: input.Reader,
		create: input.Create,
		resend: input.Resend,
		setup:  input.Setup,
		status: input.SetupStatus,
		update: input.Update,
	}
}

func (service *AccountService) Get(ctx context.Context, id string) (dto.Account, error) {
	if utils.IsNull(service) || utils.IsNull(service.Reader) {
		return dto.Account{}, authorization.ErrUnavailable
	}
	return service.Reader.Get(ctx, id)
}

func (service *AccountService) Search(ctx context.Context, request coresearch.Request) (coresearch.Result[dto.Account], error) {
	if utils.IsNull(service) || utils.IsNull(service.Reader) {
		return coresearch.Result[dto.Account]{}, authorization.ErrUnavailable
	}
	return service.Reader.Search(ctx, request)
}

func (service *AccountService) Create(ctx context.Context, request dto.Create, key string) (dto.CreateResult, error) {
	if utils.IsNull(service) || utils.IsNull(service.create) {
		return dto.CreateResult{}, authorization.ErrUnavailable
	}
	return service.create.Create(ctx, request, key)
}

func (service *AccountService) Resend(ctx context.Context, id string) error {
	if utils.IsNull(service) || utils.IsNull(service.resend) {
		return authorization.ErrUnavailable
	}
	return service.resend.Resend(ctx, id)
}

func (service *AccountService) Setup(ctx context.Context, grant string, input dto.Setup) (dto.SetupResult, error) {
	if utils.IsNull(service) || utils.IsNull(service.setup) {
		return dto.SetupResult{}, authorization.ErrUnavailable
	}
	return service.setup.Execute(ctx, grant, input)
}

func (service *AccountService) SetupStatus(ctx context.Context, grant string) (dto.SetupStatusResult, error) {
	if utils.IsNull(service) || utils.IsNull(service.status) {
		return dto.SetupStatusResult{}, authorization.ErrUnavailable
	}
	return service.status.Execute(ctx, grant)
}

func (service *AccountService) Update(ctx context.Context, id string, request dto.Update) (dto.Account, error) {
	if utils.IsNull(service) || utils.IsNull(service.update) {
		return dto.Account{}, authorization.ErrUnavailable
	}
	return service.update.Execute(ctx, id, request)
}

// Account lifecycle mutations must be applied through reviewed approvals.
func (service *AccountService) Transition(context.Context, string, string) (dto.Account, error) {
	return dto.Account{}, authorization.ErrForbidden
}
