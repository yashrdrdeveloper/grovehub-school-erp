// Package auditpolicy owns integration's Audit publication rules.
package auditpolicy

import (
	"grovehub/libs/core/utils"
	"grovehub/services/audit/client/producer"
)

const (
	Source = "integration"
	AssetConnection = "CONNECTION"
	Created = "CREATED"
	Activated = "ACTIVATED"
	Disconnected = "DISCONNECTED"
	Tested = "TESTED"
	SystemMailSenderConfigured = "SYSTEM_MAIL_SENDER_CONFIGURED"
)

func Policy() producer.Policy {
	return producer.Policy{Source: Source, ValidateActivity: ValidateActivity}
}

func ValidateActivity(data producer.Activity) bool {
	if data.Source != Source {
		return false
	}
	if data.AssetType != AssetConnection || data.AssetVersion != 0 || utils.IsInvalidUUID(data.PersonID) {
		return false
	}
	switch data.Operation {
	case Created, Activated, Disconnected, Tested, SystemMailSenderConfigured:
		return true
	default:
		return false
	}
}
