// Package auditpolicy owns Identity's safe audit projections and event rules.
package auditpolicy

import (
	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
)

func SubjectAccount(data coreevents.AuditActivity) string {
	if utils.IsEqual(data.Source, eventconstants.Source) && utils.IsEqual(data.AssetType, eventconstants.AssetAccount) {
		return data.AssetID
	}
	return ""
}

func ValidateActivity(data coreevents.AuditActivity) bool {
	if utils.IsNotEqual(data.Source, eventconstants.Source) {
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
	case eventconstants.LoginSucceeded, eventconstants.PasswordReset, eventconstants.PasswordChanged, eventconstants.Logout, eventconstants.LogoutAll, eventconstants.SessionRevoked, eventconstants.Reauthenticated, eventconstants.ReauthenticationFailed:
		return true
	default:
		return false
	}
}
