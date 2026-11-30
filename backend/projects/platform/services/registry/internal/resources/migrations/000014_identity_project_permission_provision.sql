-- +goose Up
-- Explicit grant required; catalog registration and activation do not confer this capability.
INSERT INTO registry.capabilities(code, scope) VALUES ('identity.capabilities.provision', 'PROJECT');

-- +goose Down
DELETE FROM registry.capabilities WHERE code = 'identity.capabilities.provision' AND scope = 'PROJECT';
