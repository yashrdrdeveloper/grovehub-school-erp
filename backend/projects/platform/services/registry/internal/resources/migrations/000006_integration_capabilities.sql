-- +goose Up
-- Register Integration's delegated tenant operations without granting access.
INSERT INTO registry.capabilities(code, scope) VALUES
    ('integration.action', 'TENANT'),
    ('integration.create', 'TENANT'),
    ('integration.disconnect', 'TENANT'),
    ('integration.get', 'TENANT'),
    ('integration.list', 'TENANT'),
    ('integration.oauth.start', 'TENANT'),
    ('integration.provider', 'TENANT'),
    ('integration.providers', 'TENANT'),
    ('integration.systemmail', 'TENANT'),
    ('integration.test', 'TENANT'),
    ('integration.tests', 'TENANT'),
    ('integration.watch', 'TENANT');

-- +goose Down
DELETE FROM registry.capabilities WHERE (code, scope) IN (
    ('integration.action', 'TENANT'),
    ('integration.create', 'TENANT'),
    ('integration.disconnect', 'TENANT'),
    ('integration.get', 'TENANT'),
    ('integration.list', 'TENANT'),
    ('integration.oauth.start', 'TENANT'),
    ('integration.provider', 'TENANT'),
    ('integration.providers', 'TENANT'),
    ('integration.systemmail', 'TENANT'),
    ('integration.test', 'TENANT'),
    ('integration.tests', 'TENANT'),
    ('integration.watch', 'TENANT')
);
