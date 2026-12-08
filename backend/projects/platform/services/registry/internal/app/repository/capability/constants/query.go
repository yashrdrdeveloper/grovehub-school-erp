package constants

const (
	RegisterCapabilities = `INSERT INTO registry.capabilities(code, scope, registered_by_workload_id)
VALUES (?, ?, ?) ON CONFLICT (code, scope) DO NOTHING`
	RegisteredByCapability      = "SELECT registered_by_workload_id::text FROM registry.capabilities WHERE code = ? AND scope = ?"
	CapabilityScopeConflict     = "SELECT EXISTS (SELECT 1 FROM registry.capabilities WHERE code = ? AND scope <> ?)"
	RegisterUnownedCapabilities = `INSERT INTO registry.capabilities(code, scope, registered_by_workload_id)
VALUES (?, ?, NULL) ON CONFLICT (code, scope) DO NOTHING`
)
