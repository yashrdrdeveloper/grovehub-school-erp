// Package auditpolicy owns Foundation's Audit publication rules.
package auditpolicy

import (
	"grovehub/libs/core/utils"
	"grovehub/services/audit/client/producer"
	"grovehub/services/foundation/internal/app/constants/events"
)

func Policy() producer.Policy {
	return producer.Policy{Source: events.Source, ValidateActivity: ValidateActivity}
}

func ValidateActivity(data producer.Activity) bool {
	return data.Source == events.Source &&
		data.AssetType == events.AssetPerson &&
		data.AssetVersion >= 1 &&
		!utils.IsEmpty(data.ActorID) &&
		data.PersonID == data.AssetID &&
		events.ValidOperation(events.Operation(data.Operation))
}
