-- Run as the migration administrator after all six service migrations.
-- Runtime logins are provisioned separately from secret management.
DO $roles$
DECLARE
    service_name text;
    owner_role text;
    runtime_role text;
    object_name text;
BEGIN
    FOREACH service_name IN ARRAY ARRAY['audit', 'foundation', 'identity', 'infrastructure', 'integration', 'registry'] LOOP
        owner_role := 'grovehub_' || service_name || '_owner';
        runtime_role := 'grovehub_' || service_name || '_runtime';
        IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = owner_role) THEN
            EXECUTE format('CREATE ROLE %I NOLOGIN', owner_role);
        END IF;
        IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = runtime_role AND rolcanlogin) THEN
            RAISE EXCEPTION 'required LOGIN runtime role % is missing', runtime_role;
        END IF;
        EXECUTE format('GRANT CONNECT ON DATABASE %I TO %I', current_database(), runtime_role);
        EXECUTE format('ALTER SCHEMA %I OWNER TO %I', service_name, owner_role);
        FOR object_name IN
            SELECT tablename FROM pg_tables WHERE schemaname = service_name
        LOOP
            EXECUTE format('ALTER TABLE %I.%I OWNER TO %I', service_name, object_name, owner_role);
        END LOOP;
        FOR object_name IN
            SELECT sequencename FROM pg_sequences WHERE schemaname = service_name
        LOOP
            EXECUTE format('ALTER SEQUENCE %I.%I OWNER TO %I', service_name, object_name, owner_role);
        END LOOP;
        EXECUTE format('REVOKE ALL ON SCHEMA %I FROM PUBLIC', service_name);
        EXECUTE format('REVOKE ALL ON ALL TABLES IN SCHEMA %I FROM PUBLIC', service_name);
        EXECUTE format('GRANT USAGE ON SCHEMA %I TO %I', service_name, runtime_role);
        EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA %I TO %I', service_name, runtime_role);
        EXECUTE format('GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA %I TO %I', service_name, runtime_role);
        EXECUTE format(
            'ALTER DEFAULT PRIVILEGES FOR ROLE %I IN SCHEMA %I GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO %I',
            current_user, service_name, runtime_role
        );
        EXECUTE format(
            'ALTER DEFAULT PRIVILEGES FOR ROLE %I IN SCHEMA %I GRANT USAGE, SELECT ON SEQUENCES TO %I',
            current_user, service_name, runtime_role
        );
    END LOOP;

    -- Producers may atomically enqueue only. Infrastructure alone claims,
    -- retries, marks sent, and prunes messages.
    FOREACH runtime_role IN ARRAY ARRAY[
        'grovehub_foundation_runtime', 'grovehub_identity_runtime',
        'grovehub_integration_runtime'
    ] LOOP
        EXECUTE format('GRANT USAGE ON SCHEMA infrastructure TO %I', runtime_role);
        EXECUTE format('GRANT INSERT ON infrastructure.messaging TO %I', runtime_role);
    END LOOP;

    EXECUTE 'GRANT SELECT, INSERT, UPDATE, DELETE ON infrastructure.messaging TO grovehub_infrastructure_runtime';
END
$roles$;
