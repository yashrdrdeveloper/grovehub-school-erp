-- +goose Up
INSERT INTO registry.capabilities(code, scope)
VALUES ('audit.search', 'TENANT');

-- +goose Down
DELETE FROM registry.capabilities
WHERE code = 'audit.search' AND scope = 'TENANT';
