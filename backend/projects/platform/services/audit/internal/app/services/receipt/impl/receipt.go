package impl

import (
	mapper "grovehub/services/audit/internal/app/mappers/receipt"
	repository "grovehub/services/audit/internal/app/repository/mutationreceipt"
	"grovehub/services/audit/internal/app/services/receipt"
	"grovehub/services/audit/internal/app/services/receipt/operations/get"
	getimpl "grovehub/services/audit/internal/app/services/receipt/operations/get/strategies/impl"
	"grovehub/services/audit/internal/app/services/receipt/operations/search"
	searchimpl "grovehub/services/audit/internal/app/services/receipt/operations/search/strategies/impl"
	"grovehub/services/audit/internal/app/services/receipt/operations/write"
	writeimpl "grovehub/services/audit/internal/app/services/receipt/operations/write/strategies/impl"
	validator "grovehub/services/audit/internal/app/validators/receipt"
)

// @Service
type Service struct {
	*write.WriteOperation
	*get.GetOperation
	*search.SearchOperation
}

var _ receipt.Service = (*Service)(nil)

func New(repo repository.Repository, rules validator.ReceiptValidator, mapping mapper.ReceiptMapper) receipt.Service {
	return &Service{
		WriteOperation:  write.New(writeimpl.New(repo, rules, mapping)),
		GetOperation:    get.New(getimpl.New(repo, rules, mapping)),
		SearchOperation: search.New(searchimpl.New(repo, rules, mapping)),
	}
}
