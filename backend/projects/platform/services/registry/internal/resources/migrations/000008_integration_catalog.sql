-- +goose Up
-- Register the independent read-only catalog capability without granting it.
INSERT INTO registry.capabilities(code, scope)
VALUES ('internal.integration.catalog.read', 'PLATFORM');

-- +goose Down
DELETE FROM registry.capabilities
WHERE code = 'internal.integration.catalog.read' AND scope = 'PLATFORM';
