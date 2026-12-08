package receipt

import (
	"grovehub/libs/platform/scope"
	dto "grovehub/services/audit/internal/app/dto/receipt"
	"grovehub/services/audit/internal/app/entity"
	mapperinput "grovehub/services/audit/internal/app/mappers/receipt/input"
)

// @Mapper ReceiptMapper
type ReceiptMapper interface {
	ToEntity(target scope.Target, workloadID string, input dto.Input) entity.MutationReceipt

	// @Mapping ProjectID=value.ProjectID
	// @Mapping TenantID=value.TenantID
	// @Mapping WorkloadID=value.WorkloadID
	// @Mapping ExecutionID=value.Input.ExecutionID
	// @Mapping ResourceType=value.Input.ResourceType
	// @Mapping ResourceID=value.Input.ResourceID
	// @Mapping Operation=value.Input.Operation
	// @Mapping PreviousVersion=value.Input.PreviousVersion
	// @Mapping CorrelationID=value.Input.CorrelationID
	// @Mapping OccurredAt=mapper.normalizeOccurredAt(value.Input.OccurredAt)
	MapEntity(value mapperinput.EntityInput) entity.MutationReceipt

	// @Mapping ProjectID=value.ProjectID
	// @Mapping TenantID=value.TenantID
	// @Mapping WorkloadID=value.WorkloadID
	// @Mapping ExecutionID=value.ExecutionID
	// @Mapping ResourceType=value.ResourceType
	// @Mapping ResourceID=value.ResourceID
	// @Mapping Operation=value.Operation
	// @Mapping PreviousVersion=mapper.formatPreviousVersion(value.PreviousVersion)
	// @Mapping CorrelationID=value.CorrelationID
	// @Mapping OccurredAt=value.OccurredAt
	ToResponse(value entity.MutationReceipt) dto.Response
}
