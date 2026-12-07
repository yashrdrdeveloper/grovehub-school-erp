package constants

import "grovehub/services/integration/internal/app/constants/communication"

const (
	Find         = "SELECT request_hash, state FROM integration.mail_deliveries WHERE tenant_id = ? AND delivery_id = ?"
	Reserve      = "INSERT INTO integration.mail_deliveries(tenant_id, delivery_id, request_hash, state) VALUES (?, ?, ?, 'DISPATCHING') ON CONFLICT (tenant_id, delivery_id) DO NOTHING"
	Accept       = "UPDATE integration.mail_deliveries SET state = 'ACCEPTED', accepted_at = clock_timestamp() WHERE tenant_id = ? AND delivery_id = ? AND request_hash = ? AND state = 'DISPATCHING'"
	ListReceipts = `
SELECT delivery_id::text AS delivery_id, state, reserved_at, accepted_at
FROM integration.mail_deliveries
WHERE tenant_id = ? AND delivery_id > CAST(? AS uuid)
ORDER BY delivery_id LIMIT ?`
	MaxReceiptPageSize = communication.MaximumReceiptPageSize
)
