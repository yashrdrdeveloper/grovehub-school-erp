-- +goose Up
-- Receipts survive normal revocation and prevent re-seeding permissions.
CREATE TABLE identity.project_permission_provision_receipts (
    tenant_id text NOT NULL,
    project_id uuid NOT NULL,
    permission_id uuid NOT NULL REFERENCES identity.permissions(permission_id) ON DELETE RESTRICT,
    account_id uuid NOT NULL,
    role_id uuid NOT NULL,
    workload_id uuid NOT NULL,
    account_version bigint NOT NULL CHECK (account_version > 0),
    tenant_generation bigint NOT NULL CHECK (tenant_generation > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, permission_id),
    FOREIGN KEY (tenant_id, account_id) REFERENCES identity.accounts(tenant_id, account_id) ON DELETE RESTRICT,
    FOREIGN KEY (tenant_id, role_id) REFERENCES identity.roles(tenant_id, role_id) ON DELETE RESTRICT
);

-- +goose Down
DROP TABLE identity.project_permission_provision_receipts;
