package impl

import (
	producer "grovehub/services/identity/internal/app/events/producers/approval"
	repo "grovehub/services/identity/internal/app/repository/approvalrequest"
	steprepo "grovehub/services/identity/internal/app/repository/approvalrequeststep"
	"grovehub/services/identity/internal/app/services/approval/operations/create/strategies"
	"grovehub/services/identity/internal/app/services/authorization"
)

// @Strategy
type Creation struct {
	repository repo.Repository
	authorizer authorization.Service
	steps      steprepo.Repository
	events     producer.Recorder
}

var _ strategies.Creation = (*Creation)(nil)

func New(repository repo.Repository, authorizer authorization.Service, steps steprepo.Repository, events producer.Recorder) strategies.Creation {
	return &Creation{repository: repository, authorizer: authorizer, steps: steps, events: events}
}
