# School generated Platform clients

Run `make generate-clients` (Docker required) before direct Go commands. Provider-owned specifications are read from the Platform service tree or an explicitly supplied, checksummed contract bundle. Generated files live in `internal/generated/<service>` and are excluded from Git.

The independent School module generates Audit, Identity, Foundation, Integration and Platform Registry SDKs. Registry is technical project/tenant/workload ownership, not the School business directory. Its SDK alone does not authorize requests; the calling workload must sign the exact request scope, capability, method, URI and audience. Runtime Registry provisioning and lifecycle orchestration are separate implementation steps.

The independent backend and shared-library release CI generate and build the SDKs without importing Platform implementations.
