// Package auditpolicy exposes the Foundation-owned publication policy to trusted composition.
package auditpolicy

import (
	"grovehub/services/audit/client/producer"
	"grovehub/services/foundation/internal/app/constants/events"
	policy "grovehub/services/foundation/internal/app/events/auditpolicy"
)

const (
	Source = events.Source
	AssetPerson = events.AssetPerson
	Created = string(events.Created)
	Updated = string(events.Updated)
	Deactivated = string(events.Deactivated)
)

func Policy() producer.Policy {
	return policy.Policy()
}

func ValidateActivity(data producer.Activity) bool {
	return policy.ValidateActivity(data)
}
