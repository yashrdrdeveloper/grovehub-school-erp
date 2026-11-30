-- +goose Up
INSERT INTO registry.capabilities(code, scope)
VALUES ('identity.auth.session.resolve', 'PROJECT');

-- +goose Down
DELETE FROM registry.capabilities
WHERE code = 'identity.auth.session.resolve' AND scope = 'PROJECT';
