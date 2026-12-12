package impl

import (
	mapper "grovehub/services/audit/internal/app/mappers/receipt"
	repository "grovehub/services/audit/internal/app/repository/mutationreceipt"
	"grovehub/services/audit/internal/app/services/receipt"
	get "grovehub/services/audit/internal/app/services/receipt/operations/get"
	getimplop "grovehub/services/audit/internal/app/services/receipt/operations/get/impl"
	getimpl "grovehub/services/audit/internal/app/services/receipt/operations/get/strategies/impl"
	search "grovehub/services/audit/internal/app/services/receipt/operations/search"
	searchimplop "grovehub/services/audit/internal/app/services/receipt/operations/search/impl"
	searchimpl "grovehub/services/audit/internal/app/services/receipt/operations/search/strategies/impl"
	write "grovehub/services/audit/internal/app/services/receipt/operations/write"
	writeimplop "grovehub/services/audit/internal/app/services/receipt/operations/write/impl"
	writeimpl "grovehub/services/audit/internal/app/services/receipt/operations/write/strategies/impl"
	validator "grovehub/services/audit/internal/app/validators/receipt"
)

// @Service
type Service struct {
	write.WriteOperation
	get.GetOperation
	search.SearchOperation
}

var _ receipt.Service = (*Service)(nil)

func New(repo repository.Repository, rules validator.ReceiptValidator, mapping mapper.ReceiptMapper) receipt.Service {
	return &Service{
		WriteOperation:  writeimplop.New(writeimpl.New(repo, rules, mapping)),
		GetOperation:    getimplop.New(getimpl.New(repo, rules, mapping)),
		SearchOperation: searchimplop.New(searchimpl.New(repo, rules, mapping)),
	}
}
