package helpers

import (
	"grovehub/libs/platform/scope"
	auditclient "grovehub/services/audit/client/producer"
	foundationevents "grovehub/services/foundation/internal/app/constants/events"
	eventflows "grovehub/services/foundation/internal/app/events/producers/person/operations/changed/flows"
)

// AuditActivity projects only identity and lifecycle metadata, never contact PII.
// The producer calls it only for an eligible change and verified tenant user.
func AuditActivity(execution scope.Execution, change eventflows.Change) auditclient.Activity {
	return auditclient.Activity{
		TenantID:     execution.Target.TenantID,
		Source:       foundationevents.Source,
		AssetType:    foundationevents.AssetPerson,
		AssetID:      change.New.GID,
		PersonID:     change.New.GID,
		ActorID:      execution.PrincipalID,
		Operation:    string(change.Operation),
		AssetVersion: change.New.Version,
		OccurredAt:   change.New.UpdatedAt,
	}
}
