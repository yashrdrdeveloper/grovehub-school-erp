-- +goose Up
CREATE TABLE audit.event_receipts (
    project_id uuid NOT NULL,
    tenant_id text NOT NULL,
    source_event_id uuid NOT NULL,
    audit_id uuid NOT NULL,
    received_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    PRIMARY KEY(project_id,source_event_id),
    UNIQUE(project_id,tenant_id,source_event_id,audit_id),
    FOREIGN KEY(project_id,tenant_id,audit_id) REFERENCES audit.activities(project_id,tenant_id,audit_id)
);
INSERT INTO audit.event_receipts(project_id,tenant_id,source_event_id,audit_id)
SELECT project_id,tenant_id,source_event_id,audit_id FROM audit.activities;
CREATE INDEX idx_audit_receipts_activity ON audit.event_receipts(project_id,audit_id);
CREATE TRIGGER event_receipts_immutable BEFORE UPDATE OR DELETE ON audit.event_receipts
FOR EACH ROW EXECUTE FUNCTION audit.reject_mutation();
CREATE TRIGGER event_receipts_no_truncate BEFORE TRUNCATE ON audit.event_receipts
FOR EACH STATEMENT EXECUTE FUNCTION audit.reject_mutation();

CREATE TABLE audit.replay_runs (
    replay_id uuid PRIMARY KEY,
    project_id uuid NOT NULL,
    tenant_id text NOT NULL CHECK (tenant_id <> ''),
    source_event_id uuid NOT NULL,
    audit_id uuid NOT NULL,
    operator_label text NOT NULL CHECK (length(operator_label) BETWEEN 1 AND 128),
    replayed_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    FOREIGN KEY(project_id,tenant_id,source_event_id,audit_id) REFERENCES audit.event_receipts(project_id,tenant_id,source_event_id,audit_id)
);
CREATE INDEX idx_audit_replay_tenant_time ON audit.replay_runs(project_id,tenant_id,replayed_at DESC);
CREATE TRIGGER replay_runs_immutable BEFORE UPDATE OR DELETE ON audit.replay_runs
FOR EACH ROW EXECUTE FUNCTION audit.reject_mutation();
CREATE TRIGGER replay_runs_no_truncate BEFORE TRUNCATE ON audit.replay_runs
FOR EACH STATEMENT EXECUTE FUNCTION audit.reject_mutation();

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM audit.replay_runs)
       OR EXISTS (SELECT 1 FROM audit.event_receipts r JOIN audit.activities a USING (project_id,tenant_id,audit_id) WHERE r.source_event_id <> a.source_event_id) THEN
        RAISE EXCEPTION 'audit replay and receipt history must be preserved';
    END IF;
END;
$$;
-- +goose StatementEnd
DROP TABLE audit.replay_runs;
DROP TABLE audit.event_receipts;
