-- +goose Up
CREATE TABLE audit.project_activities (
    project_id uuid NOT NULL,
    event_id uuid NOT NULL,
    workload_id uuid NOT NULL,
    actor_id uuid NOT NULL,
    resource_id uuid NOT NULL,
    operation varchar(128) NOT NULL,
    occurred_at timestamptz NOT NULL,
    correlation_id uuid,
    ingested_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    PRIMARY KEY(project_id,event_id)
);
CREATE INDEX project_activities_scope_order ON audit.project_activities(project_id,occurred_at DESC,event_id DESC);
CREATE TRIGGER project_activities_immutable BEFORE UPDATE OR DELETE ON audit.project_activities
FOR EACH ROW EXECUTE FUNCTION audit.reject_mutation();
CREATE TRIGGER project_activities_no_truncate BEFORE TRUNCATE ON audit.project_activities
FOR EACH STATEMENT EXECUTE FUNCTION audit.reject_mutation();
-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
    RAISE EXCEPTION 'project activity history must be preserved';
END;
$$;
-- +goose StatementEnd
