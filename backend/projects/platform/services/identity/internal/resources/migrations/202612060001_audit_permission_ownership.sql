-- +goose Up
-- Keep existing role and tenant feature references by retaining row IDs while
-- moving the Audit catalog entries into Audit's namespace and ownership.
UPDATE identity.features
SET code = 'AUDIT_ACTIVITY_MANAGEMENT', module = 'AUDIT', name = 'Audit activity'
WHERE code = 'IDENTITY_AUDIT_MANAGEMENT' AND module = 'IDENTITY';

UPDATE identity.permissions
SET code = 'AUDIT_ACTIVITY_VIEW', module = 'AUDIT', name = 'View tenant audit activity'
WHERE code = 'IDENTITY_AUDIT_VIEW' AND module = 'IDENTITY';

-- +goose Down
UPDATE identity.permissions
SET code = 'IDENTITY_AUDIT_VIEW', module = 'IDENTITY', name = 'View tenant RBAC audit history'
WHERE code = 'AUDIT_ACTIVITY_VIEW' AND module = 'AUDIT';

UPDATE identity.features
SET code = 'IDENTITY_AUDIT_MANAGEMENT', module = 'IDENTITY', name = 'Audit management'
WHERE code = 'AUDIT_ACTIVITY_MANAGEMENT' AND module = 'AUDIT';
