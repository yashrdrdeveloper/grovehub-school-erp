// Package auditpolicy owns identity's Audit publication rules.
package auditpolicy

import (
	"grovehub/libs/core/utils"
	"grovehub/services/audit/client/producer"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
)

func Policy() producer.Policy {
	return producer.Policy{
		Source:           eventconstants.Source,
		ValidateActivity: validateActivity,
		SubjectAccount:   subjectAccount,
		ProjectEvent:     projectEvent,
	}
}

func subjectAccount(data producer.Activity) string {
	if utils.IsEqual(data.Source, eventconstants.Source) && utils.IsEqual(data.AssetType, eventconstants.AssetAccount) {
		return data.AssetID
	}
	return ""
}

func validateActivity(data producer.Activity) bool {
	if utils.IsNotEqual(data.eventconstants.Source, eventconstants.Source) {
		return false
	}
	if utils.IsNotEqual(data.AssetType, eventconstants.AssetAccount) || data.AssetVersion != 0 || utils.IsNotEmpty(data.PersonID) {
		return false
	}
	if utils.IsEqual(data.Operation, eventconstants.LoginFailed) {
		return utils.IsEmpty(data.ActorID)
	}
	if utils.IsNotEqual(data.ActorID, data.AssetID) {
		return false
	}
	switch data.Operation {
	case eventconstants.LoginSucceeded, eventconstants.PasswordReset, eventconstants.PasswordChanged, eventconstants.Logout, eventconstants.LogoutAll, eventconstants.SessionRevoked, eventconstants.Reauthenticated, ReauthenticationFailed:
		return true
	default:
		return false
	}
}
