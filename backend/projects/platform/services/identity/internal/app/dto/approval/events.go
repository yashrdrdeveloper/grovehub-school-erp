package approval

import (
	"time"

	kind "grovehub/services/identity/internal/app/constants/approval"
	"grovehub/services/identity/internal/app/constants/authorization"
	"grovehub/services/identity/internal/app/constants/domain"
)

type Snapshot struct {
	Status      kind.Status `json:"status"`
	Version     int64       `json:"version"`
	CurrentStep int         `json:"currentStep"`
	StepCount   int         `json:"stepCount"`
	ExpiresAt   time.Time   `json:"expiresAt"`
}

// Changed excludes raw intent, free-text reasons/comments, idempotency keys
// and session identifiers.
type Changed struct {
	TenantID      string           `json:"tenantId"`
	RequestID     string           `json:"requestId"`
	RequestType   kind.RequestType `json:"requestType"`
	PolicyID      string           `json:"policyId"`
	RequesterID   string           `json:"requesterId"`
	ActorID       string           `json:"actorId"`
	PayloadSHA256 string           `json:"payloadSha256"`
	Operation     string           `json:"operation"`
	Old           *Snapshot        `json:"old"`
	New           Snapshot         `json:"new"`
}

type RoleSnapshot struct {
	Name        string                         `json:"name"`
	Description string                         `json:"description"`
	Status      domain.RoleStatus              `json:"status"`
	Personas    []authorization.PersonaCode    `json:"personas"`
	Permissions []authorization.PermissionCode `json:"permissionCodes"`
}

type AccountSnapshot struct {
	Status           domain.AccountStatus `json:"status"`
	PrimaryRoleID    string               `json:"primaryRoleId"`
	SecondaryRoleIDs []string             `json:"secondaryRoleIds"`
}

// ResourceSnapshot is the allowlisted post-approval state of an Account or Role.
type ResourceSnapshot struct {
	ID      string           `json:"id"`
	Version int64            `json:"version"`
	Role    *RoleSnapshot    `json:"role,omitempty"`
	Account *AccountSnapshot `json:"account,omitempty"`
}

type ResourceChanged struct {
	TenantID     string           `json:"tenantId"`
	RequestID    string           `json:"requestId"`
	ActorID      string           `json:"actorId"`
	ResourceType string           `json:"resourceType"`
	Operation    kind.RequestType `json:"operation"`
	Old          ResourceSnapshot `json:"old"`
	New          ResourceSnapshot `json:"new"`
}
