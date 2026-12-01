-- +goose Up
-- Do not discard retained audit history during the pre-release cutover.
-- Lock before checking to prevent a concurrent insert between check and drop.
LOCK TABLE identity.approval_audit, identity.resource_audit, identity.role_metadata_audit, identity.account_metadata_audit IN ACCESS EXCLUSIVE MODE;
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM identity.approval_audit)
        OR EXISTS (SELECT 1 FROM identity.resource_audit)
        OR EXISTS (SELECT 1 FROM identity.role_metadata_audit)
        OR EXISTS (SELECT 1 FROM identity.account_metadata_audit) THEN
        RAISE EXCEPTION 'Identity audit history exists; reconcile with Audit and preserve an approved backup before retirement';
    END IF;
END;
$$;
-- +goose StatementEnd

-- Pre-release replacement: Audit owns searchable activity history.
-- Approval decisions, registration receipts and policy/migration receipts are
-- business state and must not be dropped.
DROP TABLE identity.approval_audit;
DROP TABLE identity.resource_audit;
DROP TABLE identity.role_metadata_audit;
DROP TABLE identity.account_metadata_audit;
DROP FUNCTION identity.reject_approval_audit_mutation();

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
    RAISE EXCEPTION 'retired Identity audit journals cannot be restored; restore an approved database backup instead';
END;
$$;
-- +goose StatementEnd
