package auditpolicy

import (
	coreevents "grovehub/libs/core/events"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	"grovehub/services/identity/internal/app/events/producers/invitation"
)

// projectEvent selects Identity-owned schemas and returns only approved fields.
func ProjectEvent(eventType string, payload []byte) (coreevents.AuditActivity, bool) {
	switch eventType {
	case eventconstants.AccountChanged,
		eventconstants.RegistrationChanged,
		eventconstants.AccountMetadataChanged,
		eventconstants.AccountAuthorityChanged:
		return projectSnapshot(eventType, payload, eventconstants.AssetAccount)
	case eventconstants.RoleChanged, eventconstants.RoleMetadataChanged:
		return projectSnapshot(eventType, payload, eventconstants.AssetRole)
	case eventconstants.ApprovalChanged:
		return projectSnapshot(eventType, payload, eventconstants.AssetApproval)
	case invitation.EventType:
		return projectInvitation(eventType, payload)
	default:
		return coreevents.AuditActivity{}, false
	}
}
