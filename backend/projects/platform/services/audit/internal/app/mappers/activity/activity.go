package activity

import (
	coreevents "grovehub/libs/core/events"
	dto "grovehub/services/audit/internal/app/dto/activity"
	"grovehub/services/audit/internal/app/entity"
)

// @Mapper ActivityMapper
type ActivityMapper interface {
	// @Mapping AuditID=value.AuditID
	// @Mapping SourceEventID=value.SourceEventID
	// @Mapping AssetType=value.AssetType
	// @Mapping AssetID=value.AssetID
	// @Mapping AuditType=value.AuditType
	// @Mapping Operation=value.Operation
	// @Mapping Source=value.Source
	// @Mapping OccurrenceID=value.OccurrenceID
	// @Mapping AssetVersion=value.AssetVersion
	// @Mapping ActorID=value.ActorID
	// @Mapping SubjectAccountID=value.SubjectAccountID
	// @Mapping PersonID=value.PersonID
	// @Mapping Data=value.Data
	// @Mapping OccurredAt=value.OccurredAt
	// @Mapping IngestedAt=value.IngestedAt
	ToResponse(value entity.Activity) dto.ActivityResponse
	ToResponses(values []entity.Activity) []dto.ActivityResponse
	FromEvent(value coreevents.Envelope[coreevents.AuditActivity]) entity.Activity
}
