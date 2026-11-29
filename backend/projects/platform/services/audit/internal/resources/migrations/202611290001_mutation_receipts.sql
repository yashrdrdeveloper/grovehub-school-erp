-- +goose Up
CREATE TABLE audit.mutation_receipts (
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
);
CREATE INDEX mutation_receipts_scope_order_idx ON audit.mutation_receipts(project_id,tenant_id,occurred_at DESC,execution_id DESC);
-- +goose Down
DROP TABLE audit.mutation_receipts;
