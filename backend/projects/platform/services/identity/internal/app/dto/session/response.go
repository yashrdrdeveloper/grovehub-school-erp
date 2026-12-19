package session

import "time"

// ResolveResponse exposes the verified session principal to a trusted project
// gateway. The caller is authenticated by the restricted workload route and
// must still enforce its own project authorization policy.
type ResolveResponse struct {
	ProjectID         string    `json:"projectId"`
	AccountID         string    `json:"accountId"`
	PersonGID         string    `json:"personGid"`
	TenantID          string    `json:"tenantId"`
	SessionID         string    `json:"sessionId"`
	SessionGeneration int64     `json:"sessionGeneration"`
	Admin             bool      `json:"admin"`
	AuthenticatedAt   time.Time `json:"authenticatedAt"`
}
