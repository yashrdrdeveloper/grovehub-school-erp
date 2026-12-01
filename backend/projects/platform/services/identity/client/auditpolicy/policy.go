// Package auditpolicy owns identity's Audit publication rules.
package auditpolicy

import (
	"grovehub/libs/core/utils"
	"grovehub/services/audit/client/producer"
)

const (
	Source                 = "identity"
	AssetAccount           = "ACCOUNT"
	LoginFailed            = "LOGIN_FAILED"
	LoginSucceeded         = "LOGIN_SUCCEEDED"
	PasswordReset          = "PASSWORD_RESET"
	PasswordChanged        = "PASSWORD_CHANGED"
	Logout                 = "LOGOUT"
	LogoutAll              = "LOGOUT_ALL"
	SessionRevoked         = "SESSION_REVOKED"
	Reauthenticated        = "REAUTHENTICATED"
	ReauthenticationFailed = "REAUTHENTICATION_FAILED"
)

func Policy() producer.Policy {
	return producer.Policy{
		Source:           Source,
		ValidateActivity: ValidateActivity,
		SubjectAccount:   subjectAccount,
		ProjectEvent:     ProjectEvent,
	}
}

func subjectAccount(data producer.Activity) string {
	if utils.IsEqual(data.Source, Source) && utils.IsEqual(data.AssetType, AssetAccount) {
		return data.AssetID
	}
	return ""
}

func ValidateActivity(data producer.Activity) bool {
	if utils.IsNotEqual(data.Source, Source) {
		return false
	}
	if utils.IsNotEqual(data.AssetType, AssetAccount) || data.AssetVersion != 0 || utils.IsNotEmpty(data.PersonID) {
		return false
	}
	if utils.IsEqual(data.Operation, LoginFailed) {
		return utils.IsEmpty(data.ActorID)
	}
	if utils.IsNotEqual(data.ActorID, data.AssetID) {
		return false
	}
	switch data.Operation {
	case LoginSucceeded, PasswordReset, PasswordChanged, Logout, LogoutAll, SessionRevoked, Reauthenticated, ReauthenticationFailed:
		return true
	default:
		return false
	}
}
