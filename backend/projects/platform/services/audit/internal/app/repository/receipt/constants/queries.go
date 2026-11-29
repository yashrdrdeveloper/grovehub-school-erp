package constants

const Schema = `CREATE TABLE IF NOT EXISTS audit.mutation_receipts (
	project_id uuid NOT NULL,
	tenant_id uuid NOT NULL,
	execution_id uuid NOT NULL,
	workload_id uuid NOT NULL,
	resource_type varchar(128) NOT NULL,
	resource_id varchar(256) NOT NULL,
	operation varchar(128) NOT NULL,
	previous_version bigint NOT NULL CHECK (previous_version >= 0),
	correlation_id uuid,
	occurred_at timestamptz NOT NULL,
	PRIMARY KEY (project_id, tenant_id, execution_id)
)`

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
