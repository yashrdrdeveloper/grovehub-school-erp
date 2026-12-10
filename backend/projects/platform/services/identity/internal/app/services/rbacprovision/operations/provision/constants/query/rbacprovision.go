package query

const Lock = `LOCK TABLE identity.accounts, identity.roles, identity.role_personas,
identity.role_permissions, identity.account_roles, identity.features, identity.permissions,
identity.tenant_features IN SHARE ROW EXCLUSIVE MODE`
