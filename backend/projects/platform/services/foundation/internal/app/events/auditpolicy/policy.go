// Package auditpolicy owns Foundation's Audit publication rules.
package auditpolicy

import (
	"grovehub/libs/core/utils"
	"grovehub/services/audit/client/producer"
	"grovehub/services/foundation/internal/app/constants/events"
	eventhelpers "grovehub/services/foundation/internal/app/events/helpers"
)

func Policy() producer.Policy {
	return producer.Policy{Source: events.Source, ValidateActivity: validateActivity}
}

func validateActivity(data producer.Activity) bool {
	return utils.IsEqual(data.Source, events.Source) &&
		utils.IsEqual(data.AssetType, events.AssetPerson) &&
		data.AssetVersion >= 1 &&
		utils.IsNotEmpty(data.ActorID) &&
		utils.IsEqual(data.PersonID, data.AssetID) &&
		eventhelpers.IsValidOperation(events.Operation(data.Operation))
}
