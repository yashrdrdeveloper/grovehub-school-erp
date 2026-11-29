-- +goose Up
-- The same PostgreSQL database is required so business writes and
-- the Infrastructure message record commit together.
CREATE SCHEMA IF NOT EXISTS infrastructure;

CREATE TABLE infrastructure.messaging (
    scope_level text NOT NULL,
    project_id text NOT NULL,
    tenant_id text NOT NULL,
    event_id text NOT NULL CHECK (length(btrim(event_id)) > 0),
    topic text NOT NULL,
    payload bytea NOT NULL,
    metadata jsonb NOT NULL DEFAULT '{}'::jsonb,
    status text NOT NULL DEFAULT 'PENDING',
    attempts integer NOT NULL DEFAULT 0,
    next_attempt_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    lease_until timestamptz,
    created_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    published_at timestamptz,
    PRIMARY KEY (scope_level, project_id, tenant_id, event_id),
    CONSTRAINT chk_messaging_scope CHECK (
        (scope_level = 'PLATFORM' AND project_id = '' AND tenant_id = '')
        OR (scope_level = 'PROJECT' AND project_id <> '' AND tenant_id = '')
        OR (scope_level = 'TENANT' AND project_id <> '' AND tenant_id <> '')
    ),
    CONSTRAINT chk_messaging_metadata_scope CHECK (
        metadata ? 'scope-level' AND metadata->>'scope-level' IS NOT NULL
        AND metadata->>'scope-level' = scope_level
        AND COALESCE(metadata->>'project-id', '') = project_id
        AND COALESCE(metadata->>'tenant-id', '') = tenant_id
    ),
    CONSTRAINT chk_infrastructure_messaging_status CHECK (status IN ('PENDING', 'SENDING', 'SENT')),
    CONSTRAINT chk_infrastructure_messaging_attempts CHECK (attempts >= 0)
);

CREATE INDEX idx_infrastructure_messaging_pending
    ON infrastructure.messaging (next_attempt_at, created_at)
    WHERE status = 'PENDING';

CREATE INDEX idx_infrastructure_messaging_leases
    ON infrastructure.messaging (lease_until)
    WHERE status = 'SENDING';

CREATE INDEX idx_infrastructure_messaging_sent_retention
    ON infrastructure.messaging (published_at, scope_level, project_id, tenant_id, event_id)
    WHERE status = 'SENT';

-- +goose Down
DROP TABLE IF EXISTS infrastructure.messaging;
