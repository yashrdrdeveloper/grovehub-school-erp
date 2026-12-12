package impl

import (
	"grovehub/services/audit/internal/app/accessor/identity"
	mapper "grovehub/services/audit/internal/app/mappers/activity"
	repo "grovehub/services/audit/internal/app/repository/activity"
	"grovehub/services/audit/internal/app/services/activity"
	search "grovehub/services/audit/internal/app/services/activity/operations/search"
	searchimplop "grovehub/services/audit/internal/app/services/activity/operations/search/impl"
	searchimpl "grovehub/services/audit/internal/app/services/activity/operations/search/strategies/impl"
	validator "grovehub/services/audit/internal/app/validators/activity"
)

// @Service
type Service struct {
	search.SearchOperation
}

var _ activity.Service = (*Service)(nil)

func New(repository repo.Repository, access identity.Accessor, rules validator.ActivityValidator, mapping mapper.ActivityMapper) activity.Service {
	return &Service{
		SearchOperation: searchimplop.New(searchimpl.New(repository, access, rules, mapping)),
	}
}
