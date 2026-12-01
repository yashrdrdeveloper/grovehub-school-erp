// Package auditpolicy owns foundation's Audit publication rules.
package auditpolicy

import (
	"grovehub/services/audit/client/producer"
)

const (
	Source      = "foundation"
	AssetPerson = "PERSON"
	Created     = "CREATED"
	Updated     = "UPDATED"
	Deactivated = "DEACTIVATED"
)

func Policy() producer.Policy {
	return producer.Policy{Source: Source, ValidateActivity: ValidateActivity}
}

func ValidateActivity(data producer.Activity) bool {
	if data.Source != Source {
		return false
	}
	if data.AssetType != AssetPerson || data.AssetVersion < 1 || data.ActorID == "" || data.PersonID != data.AssetID {
		return false
	}
	switch data.Operation {
	case Created, Updated, Deactivated:
		return true
	default:
		return false
	}
}
