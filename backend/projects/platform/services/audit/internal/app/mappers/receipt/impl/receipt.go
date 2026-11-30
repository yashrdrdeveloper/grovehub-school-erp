package impl

import (
	"strconv"
	"time"

	"grovehub/libs/platform/scope"
	dto "grovehub/services/audit/internal/app/dto/receipt"
	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/audit/internal/app/mappers/receipt"
)

type ReceiptMapper struct{}

var _ receipt.ReceiptMapper = (*ReceiptMapper)(nil)

func NewReceiptMapper() receipt.ReceiptMapper {
	return &ReceiptMapper{}
}

func (mapper *ReceiptMapper) ToEntity(target scope.Target, workloadID string, input dto.Input) entity.MutationReceipt {
	return entity.MutationReceipt{
		ProjectID: target.ProjectID, TenantID: target.TenantID,
		ExecutionID: input.ExecutionID, WorkloadID: workloadID,
		ResourceType: input.ResourceType, ResourceID: input.ResourceID,
		Operation: input.Operation, PreviousVersion: input.PreviousVersion,
		CorrelationID: input.CorrelationID, OccurredAt: input.OccurredAt.UTC().Truncate(time.Microsecond),
	}
}

func (mapper *ReceiptMapper) formatPreviousVersion(value int64) string {
	return strconv.FormatInt(value, 10)
}
