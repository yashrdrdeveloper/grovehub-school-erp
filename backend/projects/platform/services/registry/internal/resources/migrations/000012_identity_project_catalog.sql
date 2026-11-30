-- +goose Up
INSERT INTO registry.capabilities(code, scope) VALUES ('identity.capabilities.register', 'PROJECT');

-- +goose Down
DELETE FROM registry.capabilities WHERE code = 'identity.capabilities.register' AND scope = 'PROJECT';
