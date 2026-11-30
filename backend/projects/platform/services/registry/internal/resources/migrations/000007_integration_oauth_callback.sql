-- +goose Up
INSERT INTO registry.capabilities(code, scope)
VALUES ('integration.oauth.callback', 'PROJECT');

-- +goose Down
DELETE FROM registry.capabilities
WHERE code = 'integration.oauth.callback' AND scope = 'PROJECT';
