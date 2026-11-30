-- +goose Up
CREATE TABLE identity.tenant_rbac_provision_receipts (
    receipt_id uuid PRIMARY KEY,
    tenant_id text NOT NULL UNIQUE,
    operator_id uuid NOT NULL,
    input_sha256 text NOT NULL CHECK (input_sha256 ~ '^[0-9a-f]{64}$'),
    result jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE identity.tenant_rbac_provision_receipts;
