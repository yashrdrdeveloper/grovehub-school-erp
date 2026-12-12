package session

// ResolveResponse exposes only the tenant selector needed by the caller.
type ResolveResponse struct {
	TenantID string `json:"tenantId"`
}
