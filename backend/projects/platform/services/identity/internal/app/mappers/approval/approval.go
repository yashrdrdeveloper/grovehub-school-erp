package approval

import (
	dto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/entity"
)

// ToSummary exposes only the review-list projection, never the stored payload
// or internal idempotency and integrity fields.
func ToSummary(request entity.ApprovalRequest) dto.Summary {
	return dto.Summary{
		RequestID:   request.RequestID,
		RequesterID: request.RequesterID,
		RequestType: request.RequestType,
		Status:      request.Status,
		CurrentStep: request.CurrentStep,
		StepCount:   request.StepCount,
		Version:     request.Version,
		CreatedAt:   request.CreatedAt,
		UpdatedAt:   request.UpdatedAt,
		ExpiresAt:   request.ExpiresAt,
	}
}

// ToDetail is called only after scoped visibility and intent verification.
// Copy the payload so the presentation DTO cannot mutate the source snapshot.
func ToDetail(request entity.ApprovalRequest) dto.Detail {
	return dto.Detail{
		Summary:  ToSummary(request),
		PolicyID: request.PolicyID,
		Intent:   append([]byte(nil), request.Payload...),
		Reason:   request.Reason,
	}
}
