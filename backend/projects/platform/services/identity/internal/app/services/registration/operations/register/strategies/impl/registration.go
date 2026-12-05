package impl

import (
	foundation "grovehub/services/identity/internal/app/accessor/foundation"
	producer "grovehub/services/identity/internal/app/events/producers/registration"
	repo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/approvalpolicy"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/registration/operations/register/strategies"
)

// @Strategy
type Registration struct {
	writer     repo.RegistrationWriter
	foundation foundation.Client
	readiness  approvalpolicy.Readiness
	authorizer authorization.Service
	events     producer.Producer
}

var _ strategies.Registration = (*Registration)(nil)

func New(writer repo.RegistrationWriter, foundationClient foundation.Client, readiness approvalpolicy.Readiness, authorizer authorization.Service, events producer.Producer) strategies.Registration {
	return &Registration{writer: writer, foundation: foundationClient, readiness: readiness, authorizer: authorizer, events: events}
}
