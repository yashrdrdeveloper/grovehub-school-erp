package impl

import (
	"grovehub/services/audit/internal/app/accessor/identity"
	mapperimpl "grovehub/services/audit/internal/app/mappers/activity/impl"
	repo "grovehub/services/audit/internal/app/repository/activity"
	"grovehub/services/audit/internal/app/services/activity"
	"grovehub/services/audit/internal/app/services/activity/operations/search"
	searchimpl "grovehub/services/audit/internal/app/services/activity/operations/search/strategies/impl"
	validatorimpl "grovehub/services/audit/internal/app/validators/activity/impl"
)

// @Service
type Service struct {
	*search.SearchOperation
}

var _ activity.Service = (*Service)(nil)

func New(repository repo.Repository, access identity.Accessor) activity.Service {
	rules := validatorimpl.New()
	mapping := mapperimpl.NewActivityMapper()

	return &Service{
		SearchOperation: search.New(searchimpl.New(repository, access, rules, mapping)),
	}
}
