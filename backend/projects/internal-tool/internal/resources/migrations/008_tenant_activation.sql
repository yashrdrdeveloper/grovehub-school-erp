ALTER TABLE internal_tool.tenant_provisioning DROP CONSTRAINT tenant_provisioning_stage_check;
ALTER TABLE internal_tool.tenant_provisioning ADD CONSTRAINT tenant_provisioning_stage_check CHECK(stage IN ('REQUESTED','TENANT_CREATED','METADATA_VERIFIED','ACTIVATING','ACTIVATED'));
ALTER TABLE internal_tool.tenant_provisioning ADD COLUMN activation_execution_id uuid REFERENCES internal_tool.executions(id);
ALTER TABLE internal_tool.tenant_provisioning ADD CONSTRAINT tenant_provisioning_activation_check CHECK((stage IN ('ACTIVATING','ACTIVATED')) = (activation_execution_id IS NOT NULL));
