-- +goose Up
INSERT INTO registry.capabilities(code, scope)
VALUES ('integration.mail.reconciliation.read', 'PLATFORM');

-- +goose Down
DELETE FROM registry.capabilities
WHERE code = 'integration.mail.reconciliation.read' AND scope = 'PLATFORM';
