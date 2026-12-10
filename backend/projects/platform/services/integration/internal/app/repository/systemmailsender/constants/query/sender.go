package query

const Tenant = `tenant_id = ?`
const Set = `INSERT INTO integration.system_mail_senders (tenant_id, connection_id, updated_at)
VALUES (?, ?, ?) ON CONFLICT (tenant_id) DO UPDATE SET connection_id = EXCLUDED.connection_id, updated_at = EXCLUDED.updated_at`
