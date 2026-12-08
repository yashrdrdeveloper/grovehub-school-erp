package impl

import (
	"strconv"
	"time"

	"grovehub/libs/platform/scope"
	dto "grovehub/services/audit/internal/app/dto/receipt"
	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/audit/internal/app/mappers/helpers"
	"grovehub/services/audit/internal/app/mappers/receipt"
	mapperinput "grovehub/services/audit/internal/app/mappers/receipt/input"
)

type ReceiptMapper struct{}

var _ receipt.ReceiptMapper = (*ReceiptMapper)(nil)

func NewReceiptMapper() receipt.ReceiptMapper {
	return &ReceiptMapper{}
}

func (mapper *ReceiptMapper) ToEntity(target scope.Target, workloadID string, input dto.Input) entity.MutationReceipt {
	return mapper.MapEntity(mapperinput.EntityInput{
		ProjectID:  target.ProjectID,
		TenantID:   target.TenantID,
		WorkloadID: workloadID,
		Input:      input,
	})
}

func (mapper *ReceiptMapper) formatPreviousVersion(value int64) string {
	return strconv.FormatInt(value, 10)
}

func (mapper *ReceiptMapper) normalizeOccurredAt(value time.Time) time.Time {
	return helpers.NormalizeOccurredAt(value)
}
