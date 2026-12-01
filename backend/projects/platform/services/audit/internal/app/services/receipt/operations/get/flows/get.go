package flows

import (
	"grovehub/libs/platform/scope"
	"grovehub/services/audit/internal/app/entity"
)

type Get struct {
	Target      scope.Target
	ExecutionID string
	Value       entity.MutationReceipt
}
