package flows

import (
	"grovehub/libs/platform/scope"
	dto "grovehub/services/audit/internal/app/dto/receipt"
	"grovehub/services/audit/internal/app/entity"
)

type Search struct {
	Target  scope.Target
	Request dto.SearchInput
	Rows    []entity.MutationReceipt
}
