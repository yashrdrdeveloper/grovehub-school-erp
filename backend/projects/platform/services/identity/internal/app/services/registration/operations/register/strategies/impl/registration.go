package impl

import (
	foundation "grovehub/services/identity/internal/app/accessor/foundation"
	producer "grovehub/services/identity/internal/app/events/producers/registration"
	repo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountmembership"
	"grovehub/services/identity/internal/app/repository/registrationreceipt"
	"grovehub/services/identity/internal/app/services/approvalpolicy"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/registration/operations/register/strategies"
)

// @Strategy
type Registration struct {
	accounts    repo.Repository
	memberships accountmembership.Repository
	receipts    registrationreceipt.Repository
	foundation  foundation.Accessor
	readiness   approvalpolicy.Readiness
	authorizer  authorization.Service
	events      producer.Producer
}

var _ strategies.Registration = (*Registration)(nil)

func New(accounts repo.Repository, memberships accountmembership.Repository, receipts registrationreceipt.Repository, foundationClient foundation.Accessor, readiness approvalpolicy.Readiness, authorizer authorization.Service, events producer.Producer) strategies.Registration {
	return &Registration{accounts: accounts, memberships: memberships, receipts: receipts, foundation: foundationClient, readiness: readiness, authorizer: authorizer, events: events}
}
