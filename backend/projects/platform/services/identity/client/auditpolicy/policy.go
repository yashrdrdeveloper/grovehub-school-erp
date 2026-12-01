// Package auditpolicy owns identity's Audit publication rules.
package auditpolicy

import (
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
	if data.Source == Source && data.AssetType == AssetAccount {
		return data.AssetID
	}
	return ""
}

func ValidateActivity(data producer.Activity) bool {
	if data.Source != Source {
		return false
	}
	if data.AssetType != AssetAccount || data.AssetVersion != 0 || data.PersonID != "" {
		return false
	}
	if data.Operation == LoginFailed {
		return data.ActorID == ""
	}
	if data.ActorID != data.AssetID {
		return false
	}
	switch data.Operation {
	case LoginSucceeded, PasswordReset, PasswordChanged, Logout, LogoutAll, SessionRevoked, Reauthenticated, ReauthenticationFailed:
		return true
	default:
		return false
	}
}
