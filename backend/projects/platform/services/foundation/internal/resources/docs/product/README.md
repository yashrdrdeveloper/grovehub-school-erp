# Foundation — Product Workflows

Foundation supports Person creation/lookup, search, partial update, contact management through the Person aggregate, and deactivation.

- [api_workflows.md](api_workflows.md) contains **all current restricted Person endpoints**, request examples, expected outcomes, negative cases and repeatable steps.
- Canonical contract: `internal/resources/api/openapi/v1/openapi.yaml`.
- Engineering implementation: [../engineering/README.md](../engineering/README.md).

**Security prerequisite:** `/foundation/restricted/persons` requires a verified platform workload execution and the exact operation capability. Use an authorized workload bearer in isolated development; a user session or tenant/project grant cannot authorize global Person operations.

Use synthetic names/contact values; avoid real user data in test transcripts. Client examples below are illustrative and must be compared to the current OpenAPI when behavior changes.
