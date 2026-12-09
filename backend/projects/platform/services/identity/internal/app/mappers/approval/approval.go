package approval

import (
	dto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/events/producers/approval/operations/changed"
)

// @Mapper Mapper
type Mapper interface {
	// ToSummary excludes payload, idempotency and integrity fields.
	// @Mapping RequestID=request.RequestID
	// @Mapping RequesterID=request.RequesterID
	// @Mapping RequestType=request.RequestType
	// @Mapping Status=request.Status
	// @Mapping CurrentStep=request.CurrentStep
	// @Mapping StepCount=request.StepCount
	// @Mapping Version=request.Version
	// @Mapping CreatedAt=request.CreatedAt
	// @Mapping UpdatedAt=request.UpdatedAt
	// @Mapping ExpiresAt=request.ExpiresAt
	ToSummary(request entity.ApprovalRequest) dto.Summary

	// ToDetail is used after scoped visibility and intent verification.
	// @Mapping Summary=mapper.ToSummary(request)
	// @Mapping PolicyID=request.PolicyID
	// @Mapping Intent=append([]byte(nil), request.Payload...)
	// @Mapping Reason=request.Reason
	ToDetail(request entity.ApprovalRequest) dto.Detail

	// ToSnapshot projects only the approval event state.
	// @Mapping Status=request.Status
	// @Mapping Version=request.Version
	// @Mapping CurrentStep=request.CurrentStep
	// @Mapping StepCount=request.StepCount
	// @Mapping ExpiresAt=request.ExpiresAt
	ToSnapshot(request entity.ApprovalRequest) changed.Snapshot
}
