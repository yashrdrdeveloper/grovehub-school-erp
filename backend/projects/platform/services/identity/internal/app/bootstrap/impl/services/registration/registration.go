package registration

import (
	foundation "grovehub/services/foundation/client/person"
	foundationaccessorimpl "grovehub/services/identity/internal/app/accessor/foundation/impl"
	producer "grovehub/services/identity/internal/app/events/producers/registration"
	repo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountmembership"
	"grovehub/services/identity/internal/app/repository/registrationreceipt"
	"grovehub/services/identity/internal/app/services/approvalpolicy"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	"grovehub/services/identity/internal/app/services/registration/operations/register"
	registerimpl "grovehub/services/identity/internal/app/services/registration/operations/register/impl"
	strategyimpl "grovehub/services/identity/internal/app/services/registration/operations/register/strategies/impl"
	validator "grovehub/services/identity/internal/app/validators/account"
)

type Dependencies struct {
	Accounts    repo.Repository
	Memberships accountmembership.Repository
	Receipts    registrationreceipt.Repository
	Foundation  foundation.Client
	Validator   validator.Validator
	Locker      authority.Locker
	Readiness   approvalpolicy.Readiness
	Authorizer  authorization.Service
	Events      producer.Producer
}

func New(input Dependencies) register.Operation {
	strategy := strategyimpl.New(input.Accounts, input.Memberships, input.Receipts, foundationaccessorimpl.New(input.Foundation), input.Readiness, input.Authorizer, input.Events)
	return registerimpl.New(strategy, input.Validator, input.Locker)
}
