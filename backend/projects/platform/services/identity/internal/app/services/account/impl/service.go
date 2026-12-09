package impl

import (
	"context"

	coreannotation "grovehub/libs/core/annotation"
	coresearch "grovehub/libs/core/search"
	"grovehub/libs/core/utils"

	dto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/services/account"
	"grovehub/services/identity/internal/app/services/account/operations/setup"
	"grovehub/services/identity/internal/app/services/account/operations/setupstatus"
	"grovehub/services/identity/internal/app/services/account/operations/update"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/registration/operations/register"
	"grovehub/services/identity/internal/app/services/registration/operations/resend"
	"grovehub/services/identity/internal/app/services/security/operations/routepolicy"
	accountvalidator "grovehub/services/identity/internal/app/validators/account"
)

// @Service
type AccountService struct {
	reader       account.Reader
	gate         routepolicy.ExecutionGate
	registration register.Operation
	resend       resend.Operation
	setup        setup.Operation
	status       setupstatus.Operation
	policy       routepolicy.Authorizer
	update       update.Operation
	validator    accountvalidator.Validator
}

var _ account.Service = (*AccountService)(nil)

type Operations struct {
	Reader       account.Reader
	Policy       routepolicy.Authorizer
	Gate         routepolicy.ExecutionGate
	Registration register.Operation
	Resend       resend.Operation
	Setup        setup.Operation
	SetupStatus  setupstatus.Operation
	Update       update.Operation
	Validator    accountvalidator.Validator
}

func NewService(input Operations) account.Service {
	return &AccountService{
		reader:       input.Reader,
		policy:       input.Policy,
		gate:         input.Gate,
		registration: input.Registration,
		resend:       input.Resend,
		setup:        input.Setup,
		status:       input.SetupStatus,
		update:       input.Update,
		validator:    input.Validator,
	}
}

func (service *AccountService) Create(ctx context.Context, request dto.Create, key string) (dto.CreateResult, error) {
	if err := service.authorize(ctx, routepolicy.AccountCreate); err != nil {
		return dto.CreateResult{}, err
	}
	if err := service.requireExecution(ctx); err != nil {
		return dto.CreateResult{}, err
	}
	if utils.IsNull(service.registration) {
		return dto.CreateResult{}, authorization.ErrUnavailable
	}
	return service.registration.Execute(ctx, request, key)
}

func (service *AccountService) Resend(ctx context.Context, id string) error {
	if err := service.authorize(ctx, routepolicy.AccountResend); err != nil {
		return err
	}
	if err := service.requireExecution(ctx); err != nil {
		return err
	}
	if utils.IsNull(service.resend) {
		return authorization.ErrUnavailable
	}
	return service.resend.Execute(ctx, id)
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
	if err := service.authorize(ctx, routepolicy.AccountUpdate); err != nil {
		return dto.Account{}, err
	}
	if err := service.requireExecution(ctx); err != nil {
		return dto.Account{}, err
	}
	if utils.IsNull(service.update) {
		return dto.Account{}, authorization.ErrUnavailable
	}
	return service.update.Execute(ctx, id, request)
}

func (service *AccountService) Get(ctx context.Context, id string) (dto.Account, error) {
	if err := service.authorize(ctx, routepolicy.AccountGet); err != nil {
		return dto.Account{}, err
	}
	if utils.IsNull(service.reader) || utils.IsNull(service.validator) {
		return dto.Account{}, authorization.ErrUnavailable
	}
	request, err := coreannotation.Process(dto.GetRequest{Params: dto.ByID{AccountID: id}}, service.validator.GetRules())
	if err != nil {
		return dto.Account{}, err
	}
	return service.reader.Get(ctx, request.Params.AccountID)
}

func (service *AccountService) Search(ctx context.Context, request coresearch.Request) (coresearch.Result[dto.Account], error) {
	if err := service.authorize(ctx, routepolicy.AccountSearch); err != nil {
		return coresearch.Result[dto.Account]{}, err
	}
	if utils.IsNull(service.reader) {
		return coresearch.Result[dto.Account]{}, authorization.ErrUnavailable
	}
	return service.reader.Search(ctx, request)
}

// Account lifecycle mutations must be applied through reviewed approvals.
func (service *AccountService) Transition(context.Context, string, string) (dto.Account, error) {
	return dto.Account{}, authorization.ErrForbidden
}

func (service *AccountService) requireExecution(ctx context.Context) error {
	if utils.IsNull(service) || utils.IsNull(service.gate) {
		return authorization.ErrForbidden
	}
	return service.gate.Require(ctx)
}

func (service *AccountService) authorize(ctx context.Context, pattern string) error {
	if utils.IsNull(ctx) || utils.IsNull(service) || utils.IsNull(service.policy) {
		return authorization.ErrUnavailable
	}
	return service.policy.Authorize(ctx, pattern)
}
