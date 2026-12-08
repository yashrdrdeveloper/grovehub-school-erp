package constants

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
	SenderTable               = "integration.connections AS c"
	SenderJoin                = "JOIN integration.system_mail_senders AS s ON s.connection_id = c.id AND s.tenant_id = c.tenant_id"
	ActiveSender              = "s.tenant_id = ? AND c.status = ?"
	ConnectionListLimit       = 200
	TestListLimit             = 100
)

const ConfigureSender = `INSERT INTO integration.system_mail_senders (tenant_id, connection_id, updated_at)
		SELECT c.tenant_id, c.id, CURRENT_TIMESTAMP
		FROM integration.connections AS c
		WHERE c.tenant_id = ? AND c.id = ? AND c.status = ?
		ON CONFLICT (tenant_id) DO UPDATE
		SET connection_id = EXCLUDED.connection_id, updated_at = EXCLUDED.updated_at`
