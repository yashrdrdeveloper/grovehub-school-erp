-- +goose Up
-- Foundation owns global person records, not tenant memberships.
-- Register capabilities without granting them to any workload.
INSERT INTO registry.capabilities(code, scope) VALUES
    ('foundation.persons.create', 'PLATFORM'),
    ('foundation.persons.get', 'PLATFORM'),
    ('foundation.persons.update', 'PLATFORM'),
    ('foundation.persons.search', 'PLATFORM'),
    ('foundation.persons.resolve', 'PLATFORM'),
    ('foundation.persons.deactivate', 'PLATFORM');

-- +goose Down
DELETE FROM registry.capabilities WHERE scope = 'PLATFORM' AND code IN (
    'foundation.persons.create', 'foundation.persons.get',
    'foundation.persons.update', 'foundation.persons.search', 'foundation.persons.resolve',
    'foundation.persons.deactivate'
);
