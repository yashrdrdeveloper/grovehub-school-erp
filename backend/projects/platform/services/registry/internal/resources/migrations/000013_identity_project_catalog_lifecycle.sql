-- +goose Up
INSERT INTO registry.capabilities(code, scope) VALUES
    ('identity.capabilities.activate', 'PROJECT'),
    ('identity.capabilities.entitlements', 'PROJECT');

-- +goose Down
DELETE FROM registry.capabilities WHERE scope = 'PROJECT' AND code IN
    ('identity.capabilities.activate', 'identity.capabilities.entitlements');
