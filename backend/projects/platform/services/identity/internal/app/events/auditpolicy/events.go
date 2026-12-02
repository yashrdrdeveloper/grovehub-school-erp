package auditpolicy

import (
	"grovehub/services/audit/client/producer"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	"grovehub/services/identity/internal/app/events/producers/invitation"
)

// projectEvent selects Identity-owned schemas and returns only approved fields.
func projectEvent(event producer.Event) (producer.Projection, bool) {
	switch event.Type {
	case eventconstants.AccountChanged,
		eventconstants.RegistrationChanged,
		eventconstants.AccountMetadataChanged,
		eventconstants.AccountAuthorityChanged:
		return projectSnapshot(event, eventconstants.AssetAccount)
	case eventconstants.RoleChanged, eventconstants.RoleMetadataChanged:
		return projectSnapshot(event, eventconstants.AssetRole)
	case eventconstants.ApprovalChanged:
		return projectSnapshot(event, eventconstants.AssetApproval)
	case invitation.EventType:
		return projectInvitation(event)
	default:
		return producer.Projection{}, false
	}
}
