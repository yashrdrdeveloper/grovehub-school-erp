-- +goose Up
-- Preserve each account's existing tenant access before moving tenant scope
-- from the global account record to the membership relation.
CREATE TABLE identity.account_memberships (
    tenant_id text NOT NULL CHECK (length(btrim(tenant_id)) > 0),
    account_id uuid NOT NULL,
    status text NOT NULL CHECK (status IN ('ACTIVE', 'PENDING_SETUP', 'SUSPENDED', 'DEACTIVATED')),
    version bigint NOT NULL DEFAULT 1 CHECK (version >= 1),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, account_id),
    FOREIGN KEY (account_id) REFERENCES identity.accounts(account_id) ON DELETE CASCADE
);

INSERT INTO identity.account_memberships(tenant_id, account_id, status, version, created_at, updated_at)
SELECT tenant_id, account_id, status, version, created_at, updated_at
FROM identity.accounts
WHERE tenant_id IS NOT NULL AND length(btrim(tenant_id)) > 0
ON CONFLICT (tenant_id, account_id) DO NOTHING;

CREATE INDEX idx_identity_memberships_account_status
    ON identity.account_memberships(account_id, status, tenant_id);

ALTER TABLE identity.sessions ADD COLUMN tenant_id text;
UPDATE identity.sessions s
SET tenant_id = m.tenant_id
FROM identity.account_memberships m
WHERE m.account_id = s.account_id AND s.tenant_id IS NULL;
UPDATE identity.sessions SET revoked_at = COALESCE(revoked_at, now()), updated_at = now()
WHERE tenant_id IS NULL;
ALTER TABLE identity.sessions ALTER COLUMN tenant_id SET NOT NULL;
ALTER TABLE identity.sessions
    ADD CONSTRAINT fk_identity_sessions_membership
    FOREIGN KEY (tenant_id, account_id)
    REFERENCES identity.account_memberships(tenant_id, account_id)
    ON DELETE CASCADE;
CREATE INDEX idx_identity_sessions_membership
    ON identity.sessions(tenant_id, account_id);

-- Tenant-owned resources must reference a membership, not a global account's
-- former tenant column. Preserve each constraint's local actor/account columns.
-- +goose StatementBegin
DO $$
DECLARE
    item record;
    rewritten text;
BEGIN
    FOR item IN
        SELECT c.conrelid::regclass AS relation_name, c.conname,
               pg_get_constraintdef(c.oid, true) AS definition
        FROM pg_constraint c
        WHERE c.contype = 'f'
          AND c.confrelid = 'identity.accounts'::regclass
          AND pg_get_constraintdef(c.oid, true) ~ 'REFERENCES identity\.accounts\s*\(tenant_id, account_id\)'
    LOOP
        rewritten := regexp_replace(
            item.definition,
            'REFERENCES identity\.accounts\s*\(tenant_id, account_id\)',
            'REFERENCES identity.account_memberships (tenant_id, account_id)'
        );
        EXECUTE format('ALTER TABLE %s DROP CONSTRAINT %I', item.relation_name, item.conname);
        EXECUTE format('ALTER TABLE %s ADD CONSTRAINT %I %s', item.relation_name, item.conname, rewritten);
    END LOOP;
END;
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
    RAISE EXCEPTION 'Identity membership migration is forward-only; restore from a verified backup to reverse it';
END;
$$;
-- +goose StatementEnd
