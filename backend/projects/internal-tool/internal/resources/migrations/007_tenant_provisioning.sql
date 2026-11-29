CREATE TABLE internal_tool.tenant_provisioning (
 project_id uuid NOT NULL,
 external_reference text NOT NULL CHECK(external_reference ~ '^[a-z][a-z0-9_-]{1,63}$'),
 name text NOT NULL CHECK(length(name) BETWEEN 1 AND 150),
 tenant_id uuid,
 stage text NOT NULL DEFAULT 'REQUESTED' CHECK(stage IN ('REQUESTED','TENANT_CREATED','METADATA_VERIFIED')),
 created_at timestamptz NOT NULL DEFAULT now(),
 updated_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(project_id,external_reference),
 UNIQUE(tenant_id),
 CHECK((stage='REQUESTED' AND tenant_id IS NULL) OR (stage<>'REQUESTED' AND tenant_id IS NOT NULL))
);
