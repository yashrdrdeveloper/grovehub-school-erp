-- +goose Up
-- Register the restricted Platform configuration read capability.
INSERT INTO registry.capabilities(code, scope)
VALUES ('internal.platform.service-configuration.read', 'PLATFORM');

-- +goose Down
DELETE FROM registry.capabilities
WHERE code = 'internal.platform.service-configuration.read' AND scope = 'PLATFORM';
