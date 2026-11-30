-- +goose Up
ALTER TABLE integration.oauth_states ADD COLUMN project_id uuid;

-- +goose Down
ALTER TABLE integration.oauth_states DROP COLUMN project_id;
