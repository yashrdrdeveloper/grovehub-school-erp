package activity

import (
	dto "grovehub/services/audit/internal/app/dto/activity"
	"grovehub/services/audit/internal/app/entity"
)

func ToResponse(value entity.Activity) dto.ActivityResponse {
	return dto.ActivityResponse{
		AuditID:          value.AuditID,
		SourceEventID:    value.SourceEventID,
		AssetType:        value.AssetType,
		AssetID:          value.AssetID,
		AuditType:        value.AuditType,
		Operation:        value.Operation,
		Source:           value.Source,
		OccurrenceID:     value.OccurrenceID,
		AssetVersion:     value.AssetVersion,
		ActorID:          value.ActorID,
		SubjectAccountID: value.SubjectAccountID,
		PersonID:         value.PersonID,
		Data:             value.Data,
		OccurredAt:       value.OccurredAt,
		IngestedAt:       value.IngestedAt,
	}
}

func ToResponses(values []entity.Activity) []dto.ActivityResponse {
	if values == nil {
		return nil
	}
	result := make([]dto.ActivityResponse, 0, len(values))
	for _, value := range values {
		result = append(result, ToResponse(value))
	}
	return result
}
