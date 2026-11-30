-- +goose Up
-- NULL project_id identifies the existing platform-owned definitions.
ALTER TABLE identity.features ADD COLUMN project_id uuid;
ALTER TABLE identity.permissions ADD COLUMN project_id uuid;

ALTER TABLE identity.features
    ADD CONSTRAINT features_project_code_check CHECK (
        (project_id IS NULL AND left(code, 8) <> 'PROJECT_')
        OR (project_id IS NOT NULL AND module <> 'IDENTITY' AND
            left(code, 41) = 'PROJECT_' || upper(replace(project_id::text, '-', '')) || '_' AND
            substring(code from 42) ~ '^[A-Z][A-Z0-9_]{0,63}$')
    ),
    ADD CONSTRAINT features_project_binding_unique UNIQUE (project_id, feature_id, module);

ALTER TABLE identity.permissions
    ADD CONSTRAINT permissions_project_code_check CHECK (
        (project_id IS NULL AND left(code, 8) <> 'PROJECT_')
        OR (project_id IS NOT NULL AND module <> 'IDENTITY' AND feature_id IS NOT NULL AND
            left(code, 41) = 'PROJECT_' || upper(replace(project_id::text, '-', '')) || '_' AND
            substring(code from 42) ~ '^[A-Z][A-Z0-9_]{0,63}$')
    ),
    ADD CONSTRAINT permissions_project_feature_fk
        FOREIGN KEY (project_id, feature_id, module)
        REFERENCES identity.features(project_id, feature_id, module);

-- +goose Down
DELETE FROM identity.permissions WHERE project_id IS NOT NULL;
DELETE FROM identity.features WHERE project_id IS NOT NULL;
ALTER TABLE identity.permissions DROP CONSTRAINT permissions_project_feature_fk,
    DROP CONSTRAINT permissions_project_code_check, DROP COLUMN project_id;
ALTER TABLE identity.features DROP CONSTRAINT features_project_binding_unique,
    DROP CONSTRAINT features_project_code_check, DROP COLUMN project_id;
