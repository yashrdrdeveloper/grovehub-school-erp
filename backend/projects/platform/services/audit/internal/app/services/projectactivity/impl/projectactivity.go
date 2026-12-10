package impl

import (
	mapper "grovehub/services/audit/internal/app/mappers/projectactivity"
	repository "grovehub/services/audit/internal/app/repository/projectactivity"
	"grovehub/services/audit/internal/app/services/projectactivity"
	"grovehub/services/audit/internal/app/services/projectactivity/operations/search"
	searchimpl "grovehub/services/audit/internal/app/services/projectactivity/operations/search/strategies/impl"
	"grovehub/services/audit/internal/app/services/projectactivity/operations/write"
	writeimpl "grovehub/services/audit/internal/app/services/projectactivity/operations/write/strategies/impl"
	validator "grovehub/services/audit/internal/app/validators/projectactivity"
)

// @Service
type Service struct {
	*write.WriteOperation
	*search.SearchOperation
}

var _ projectactivity.Service = (*Service)(nil)

func New(repo repository.Repository, rules validator.ProjectActivityValidator, mapping mapper.ProjectActivityMapper) projectactivity.Service {
	return &Service{
		WriteOperation:  write.New(writeimpl.New(repo, rules, mapping)),
		SearchOperation: search.New(searchimpl.New(repo, rules, mapping)),
	}
}
