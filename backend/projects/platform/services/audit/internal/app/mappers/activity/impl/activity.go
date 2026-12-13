package impl

import (
	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	"grovehub/services/audit/internal/app/constants/events"
	dto "grovehub/services/audit/internal/app/dto/activity"
	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/audit/internal/app/mappers/activity"
	"grovehub/services/audit/internal/app/mappers/helpers"
)

type ActivityMapper struct{}

var _ activity.ActivityMapper = (*ActivityMapper)(nil)

func NewActivityMapper() activity.ActivityMapper {
	return &ActivityMapper{}
}

func (mapper *ActivityMapper) ToResponses(values []entity.Activity) []dto.ActivityResponse {
	return helpers.MapResponses(values, mapper.ToResponse)
}

func (mapper *ActivityMapper) FromEvent(value coreevents.Envelope[coreevents.AuditActivity]) entity.Activity {
	data := value.Data
	occurrence := &data.OccurrenceID
	if data.AssetVersion > 0 {
		occurrence = nil
	}
	return entity.Activity{
		ProjectID: value.ProjectID, SourceEventID: value.EventID, TenantID: data.TenantID,
		AssetType: data.AssetType, AssetID: data.AssetID, AuditType: events.ActivityOccurred,
		Operation: data.Operation, Source: data.Source, OccurrenceID: occurrence,
		AssetVersion: data.AssetVersion, ActorID: optionalID(data.ActorID),
		PersonID: optionalID(data.PersonID), SubjectAccountID: optionalID(data.SubjectAccountID),
		Data: data.Data, OccurredAt: data.OccurredAt.UTC(),
	}
}

func optionalID(value string) *string {
	if utils.IsInvalidUUID(value) {
		return nil
	}
	return &value
}
