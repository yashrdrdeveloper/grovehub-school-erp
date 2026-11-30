package receipt

import (
	"strconv"
	"time"

	"grovehub/libs/platform/scope"
	dto "grovehub/services/audit/internal/app/dto/receipt"
	"grovehub/services/audit/internal/app/entity"
)

func ToEntity(target scope.Target, workloadID string, input dto.Input) entity.MutationReceipt {
	return entity.MutationReceipt{
		ProjectID: target.ProjectID, TenantID: target.TenantID,
		ExecutionID: input.ExecutionID, WorkloadID: workloadID,
		ResourceType: input.ResourceType, ResourceID: input.ResourceID,
		Operation: input.Operation, PreviousVersion: input.PreviousVersion,
		CorrelationID: input.CorrelationID, OccurredAt: input.OccurredAt.UTC().Truncate(time.Microsecond),
	}
}

func ToResponse(value entity.MutationReceipt) dto.Response {
	return dto.Response{
		ProjectID: value.ProjectID, TenantID: value.TenantID, WorkloadID: value.WorkloadID,
		ExecutionID: value.ExecutionID, ResourceType: value.ResourceType,
		ResourceID: value.ResourceID, Operation: value.Operation, PreviousVersion: strconv.FormatInt(value.PreviousVersion, 10),
		CorrelationID: value.CorrelationID, OccurredAt: value.OccurredAt,
	}
}
