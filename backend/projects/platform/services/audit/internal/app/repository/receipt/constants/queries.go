package constants

const Insert = `INSERT INTO audit.mutation_receipts
	(project_id,tenant_id,execution_id,workload_id,resource_type,resource_id,operation,previous_version,correlation_id,occurred_at)
	VALUES (?,?,?,?,?,?,?,?,?,?) ON CONFLICT (project_id,tenant_id,execution_id) DO NOTHING`

const Identical = `SELECT EXISTS(SELECT 1 FROM audit.mutation_receipts
	WHERE project_id=? AND tenant_id=? AND execution_id=? AND workload_id=?
	AND resource_type=? AND resource_id=? AND operation=? AND previous_version=?
	AND correlation_id IS NOT DISTINCT FROM CAST(? AS uuid) AND occurred_at=?)`

const Get = `SELECT project_id,tenant_id,execution_id,workload_id,resource_type,resource_id,operation,previous_version,correlation_id,occurred_at
	FROM audit.mutation_receipts WHERE project_id=? AND tenant_id=? AND execution_id=?`

const Check = `SELECT project_id,tenant_id,execution_id,workload_id,resource_type,resource_id,operation,previous_version,correlation_id,occurred_at FROM audit.mutation_receipts LIMIT 0`

const Search = `SELECT project_id,tenant_id,execution_id,workload_id,resource_type,resource_id,operation,previous_version,correlation_id,occurred_at
	FROM audit.mutation_receipts WHERE project_id=? AND tenant_id=?`
const ResourceTypeFilter = " AND resource_type=?"
const ResourceIDFilter = " AND resource_id=?"
const OperationFilter = " AND operation=?"
const SearchOrder = " ORDER BY occurred_at DESC,execution_id DESC LIMIT ? OFFSET ?"
