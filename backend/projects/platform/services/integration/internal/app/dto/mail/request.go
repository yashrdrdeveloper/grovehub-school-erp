package mail

type SearchRequest struct {
	TenantID string `json:"tenantId"`
	After    string `json:"after,omitempty"`
	Limit    int    `json:"limit"`
}
