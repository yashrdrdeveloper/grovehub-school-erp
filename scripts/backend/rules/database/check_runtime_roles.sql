-- Run as the migration administrator after grant-platform-runtime-roles.sql.
DO $checks$
DECLARE
    service_name text;
    runtime_role text;
    owned_table text;
    foreign_name text;
    foreign_table text;
    owner_role text;
    object_name text;
    foreign_schema text;
BEGIN
    FOREACH service_name IN ARRAY ARRAY['audit', 'foundation', 'identity', 'infrastructure', 'integration', 'registry'] LOOP
        runtime_role := 'grovehub_' || service_name || '_runtime';
        owner_role := 'grovehub_' || service_name || '_owner';
        IF NOT EXISTS (
            SELECT 1 FROM pg_namespace n JOIN pg_roles r ON r.oid = n.nspowner
            WHERE n.nspname = service_name AND r.rolname = owner_role
        ) OR EXISTS (SELECT 1 FROM pg_roles WHERE rolname = owner_role AND rolcanlogin) OR
            pg_has_role(runtime_role, owner_role, 'MEMBER') THEN
            RAISE EXCEPTION 'schema owner/runtime separation is invalid for %', service_name;
        END IF;
        FOR object_name IN
            SELECT tablename FROM pg_tables WHERE schemaname = service_name
        LOOP
            IF NOT EXISTS (
                SELECT 1 FROM pg_tables t JOIN pg_roles r ON r.rolname = t.tableowner
                WHERE t.schemaname = service_name AND t.tablename = object_name AND r.rolname = owner_role
            ) THEN
                RAISE EXCEPTION 'table %.% is not owned by %', service_name, object_name, owner_role;
            END IF;
        END LOOP;
        owned_table := CASE service_name
            WHEN 'audit' THEN 'audit.activities'
            WHEN 'foundation' THEN 'foundation.persons'
            WHEN 'identity' THEN 'identity.accounts'
            WHEN 'infrastructure' THEN 'infrastructure.messaging'
            WHEN 'integration' THEN 'integration.connections'
            WHEN 'registry' THEN 'registry.projects'
        END;
        IF NOT has_table_privilege(runtime_role, owned_table, 'SELECT') OR
            NOT has_table_privilege(runtime_role, owned_table, 'INSERT') OR
            NOT has_table_privilege(runtime_role, owned_table, 'UPDATE') OR
            NOT has_table_privilege(runtime_role, owned_table, 'DELETE') THEN
            RAISE EXCEPTION 'runtime role % is missing owner-table privileges on %', runtime_role, owned_table;
        END IF;
        IF has_schema_privilege(runtime_role, service_name, 'CREATE') THEN
            RAISE EXCEPTION 'runtime role % can create objects in schema %', runtime_role, service_name;
        END IF;
        IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = runtime_role AND (rolsuper OR rolcreatedb OR rolcreaterole)) THEN
            RAISE EXCEPTION 'runtime role % has administrative privileges', runtime_role;
        END IF;
        IF EXISTS (
            SELECT 1 FROM pg_roles r JOIN pg_auth_members m ON m.member = r.oid
            WHERE r.rolname = runtime_role
        ) THEN
            RAISE EXCEPTION 'runtime role % inherits another role', runtime_role;
        END IF;
        FOREACH foreign_schema IN ARRAY ARRAY['audit', 'foundation', 'identity', 'infrastructure', 'integration', 'registry'] LOOP
            IF foreign_schema = service_name OR
                (foreign_schema = 'infrastructure' AND runtime_role IN (
                    'grovehub_foundation_runtime', 'grovehub_identity_runtime', 'grovehub_integration_runtime'
                )) THEN
                CONTINUE;
            END IF;
            IF has_schema_privilege(runtime_role, foreign_schema, 'USAGE') OR
                has_schema_privilege(runtime_role, foreign_schema, 'CREATE') THEN
                RAISE EXCEPTION 'runtime role % has foreign schema access to %', runtime_role, foreign_schema;
            END IF;
        END LOOP;
        FOREACH foreign_name IN ARRAY ARRAY['audit', 'foundation', 'identity', 'infrastructure', 'integration', 'registry'] LOOP
            IF foreign_name = service_name THEN
                CONTINUE;
            END IF;
            FOR foreign_table IN
                SELECT schemaname || '.' || tablename FROM pg_tables WHERE schemaname = foreign_name
            LOOP
                IF foreign_name = 'infrastructure' AND runtime_role IN (
                    'grovehub_foundation_runtime', 'grovehub_identity_runtime', 'grovehub_integration_runtime'
                ) THEN
                    IF has_table_privilege(runtime_role, foreign_table, 'SELECT') OR
                        has_table_privilege(runtime_role, foreign_table, 'UPDATE') OR
                        has_table_privilege(runtime_role, foreign_table, 'DELETE') THEN
                        RAISE EXCEPTION 'runtime role % has excess transactional outbox privileges', runtime_role;
                    END IF;
                    IF foreign_table <> 'infrastructure.messaging' AND
                        (has_table_privilege(runtime_role, foreign_table, 'INSERT') OR has_table_privilege(runtime_role, foreign_table, 'SELECT')) THEN
                        RAISE EXCEPTION 'runtime role % has foreign infrastructure privileges on %', runtime_role, foreign_table;
                    END IF;
                ELSIF has_table_privilege(runtime_role, foreign_table, 'SELECT') OR
                    has_table_privilege(runtime_role, foreign_table, 'INSERT') OR
                    has_table_privilege(runtime_role, foreign_table, 'UPDATE') OR
                    has_table_privilege(runtime_role, foreign_table, 'DELETE') THEN
                    RAISE EXCEPTION 'runtime role % has foreign business privileges on %', runtime_role, foreign_table;
                END IF;
            END LOOP;
        END LOOP;
    END LOOP;

    FOREACH runtime_role IN ARRAY ARRAY['grovehub_foundation_runtime', 'grovehub_identity_runtime', 'grovehub_integration_runtime'] LOOP
        IF NOT has_table_privilege(runtime_role, 'infrastructure.messaging', 'INSERT') OR
            has_table_privilege(runtime_role, 'infrastructure.messaging', 'SELECT') OR
            has_table_privilege(runtime_role, 'infrastructure.messaging', 'UPDATE') OR
            has_table_privilege(runtime_role, 'infrastructure.messaging', 'DELETE') THEN
            RAISE EXCEPTION 'outbox transport grant for % is not least-privilege INSERT-only', runtime_role;
        END IF;
    END LOOP;
END
$checks$;
