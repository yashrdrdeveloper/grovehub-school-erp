package impl

import (
	mapperimpl "grovehub/services/audit/internal/app/mappers/receipt/impl"
	repository "grovehub/services/audit/internal/app/repository/mutationreceipt"
	"grovehub/services/audit/internal/app/services/receipt"
	"grovehub/services/audit/internal/app/services/receipt/operations/get"
	getimpl "grovehub/services/audit/internal/app/services/receipt/operations/get/strategies/impl"
	"grovehub/services/audit/internal/app/services/receipt/operations/search"
	searchimpl "grovehub/services/audit/internal/app/services/receipt/operations/search/strategies/impl"
	"grovehub/services/audit/internal/app/services/receipt/operations/write"
	writeimpl "grovehub/services/audit/internal/app/services/receipt/operations/write/strategies/impl"
	validatorimpl "grovehub/services/audit/internal/app/validators/receipt/impl"
)

// @Service
type Service struct {
	*write.WriteOperation
	*get.GetOperation
	*search.SearchOperation
}

var _ receipt.Service = (*Service)(nil)

func New(repo repository.Repository) receipt.Service {
	rules := validatorimpl.New()
	mapping := mapperimpl.NewReceiptMapper()

	return &Service{
		WriteOperation:  write.New(writeimpl.New(repo, rules, mapping)),
		GetOperation:    get.New(getimpl.New(repo, rules, mapping)),
		SearchOperation: search.New(searchimpl.New(repo, rules, mapping)),
	}
}
