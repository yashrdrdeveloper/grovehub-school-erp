package query

const (
	TenantConnection          = "tenant_id = ? AND id = ?"
	ConnectionID              = "id = ?"
	TenantOwner               = "tenant_id = ? AND owner_gid = ?"
	RelatedConnection         = "connection_id = ?"
	ValidOAuthState           = "hash = ? AND expires_at > ?"
	ProjectScope              = "project_id = ?"
	PendingProviderConnection = "id = ? AND provider = ? AND status = ?"
	LatestTest                = "id = ? AND (last_tested_at IS NULL OR last_tested_at <= ?)"
	ConnectionOrder           = "created_at DESC, id DESC"
	TestOrder                 = "completed_at DESC, id DESC"
)
