package impl

import (
	mapper "grovehub/services/audit/internal/app/mappers/projectactivity"
	repository "grovehub/services/audit/internal/app/repository/projectactivity"
	"grovehub/services/audit/internal/app/services/projectactivity"
	search "grovehub/services/audit/internal/app/services/projectactivity/operations/search"
	searchimplop "grovehub/services/audit/internal/app/services/projectactivity/operations/search/impl"
	searchimpl "grovehub/services/audit/internal/app/services/projectactivity/operations/search/strategies/impl"
	write "grovehub/services/audit/internal/app/services/projectactivity/operations/write"
	writeimplop "grovehub/services/audit/internal/app/services/projectactivity/operations/write/impl"
	writeimpl "grovehub/services/audit/internal/app/services/projectactivity/operations/write/strategies/impl"
	validator "grovehub/services/audit/internal/app/validators/projectactivity"
)

// @Service
type Service struct {
	write.WriteOperation
	search.SearchOperation
}

var _ projectactivity.Service = (*Service)(nil)

func New(repo repository.Repository, rules validator.ProjectActivityValidator, mapping mapper.ProjectActivityMapper) projectactivity.Service {
	return &Service{
		WriteOperation:  writeimplop.New(writeimpl.New(repo, rules, mapping)),
		SearchOperation: searchimplop.New(searchimpl.New(repo, rules, mapping)),
	}
}
