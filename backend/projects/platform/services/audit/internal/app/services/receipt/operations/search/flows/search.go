package flows

import (
	dto "grovehub/services/audit/internal/app/dto/receipt"
	"grovehub/libs/platform/scope"
	"grovehub/services/audit/internal/app/entity"
)

type Search struct {
	Target scope.Target
	Request dto.SearchInput
	Rows []entity.MutationReceipt
}
