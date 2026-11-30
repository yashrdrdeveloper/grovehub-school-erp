-- +goose Up
-- Tenant IDs are canonical ownership keys used by Identity and Integration.
-- Ownership and the external provisioning reference are immutable.
-- +goose StatementBegin
CREATE FUNCTION registry.enforce_tenant_identity() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.tenant_id IS DISTINCT FROM OLD.tenant_id
       OR NEW.project_id IS DISTINCT FROM OLD.project_id
       OR NEW.external_reference IS DISTINCT FROM OLD.external_reference THEN
        RAISE EXCEPTION 'registry tenant identity is immutable' USING ERRCODE = '23514';
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER registry_tenant_identity_immutable
    BEFORE UPDATE OF tenant_id, project_id, external_reference ON registry.tenants
    FOR EACH ROW EXECUTE FUNCTION registry.enforce_tenant_identity();

-- +goose Down
DROP TRIGGER registry_tenant_identity_immutable ON registry.tenants;
DROP FUNCTION registry.enforce_tenant_identity();
