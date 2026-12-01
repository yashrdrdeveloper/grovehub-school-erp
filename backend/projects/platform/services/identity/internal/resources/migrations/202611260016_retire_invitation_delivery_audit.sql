-- +goose Up
-- Do not discard retained audit history during the pre-release cutover.
-- Lock before checking to prevent a concurrent insert between check and drop.
LOCK TABLE identity.invitation_delivery_audit IN ACCESS EXCLUSIVE MODE;
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM identity.invitation_delivery_audit) THEN
        RAISE EXCEPTION 'Identity audit history exists; reconcile with Audit and preserve an approved backup before retirement';
    END IF;
END;
$$;
-- +goose StatementEnd

DROP TRIGGER invitation_delivery_audit_record ON identity.invitations;
DROP FUNCTION identity.record_invitation_delivery_audit();
DROP TABLE identity.invitation_delivery_audit;
-- Registration receipts still use this immutability guard. Preserve it.

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
    RAISE EXCEPTION 'retired invitation audit journal cannot be restored';
END;
$$;
-- +goose StatementEnd
