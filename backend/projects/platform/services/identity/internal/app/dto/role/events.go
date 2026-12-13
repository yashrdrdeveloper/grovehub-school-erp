package role

import approvaldto "grovehub/services/identity/internal/app/dto/approval"

type MetadataChanged struct {
	TenantID     string                        `json:"tenantId"`
	ActorID      string                        `json:"actorId"`
	ResourceType string                        `json:"resourceType"`
	Operation    string                        `json:"operation"`
	Old          *approvaldto.ResourceSnapshot `json:"old"`
	New          approvaldto.ResourceSnapshot  `json:"new"`
}
