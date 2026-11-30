# Backend

Backend code is organized into shared libraries, project modules and deployment configuration. All owner documentation, including README files, lives under `internal/resources/docs/`.

## Phase 2 implementation order

1. [Refactoring audit and execution plan](REFACTOR_AUDIT_PLAN.md) — mandatory first; review and refactor all six Platform services, shared dependencies and consumers.
2. [Remaining architecture implementation plan](ARCHITECTURE_PLAN.md) — implement only after the structural gate is accepted; verification follows separately.

R0 tracking: [audit ledger](REFACTOR_AUDIT_LEDGER.md) and [baseline file inventory](REFACTOR_AUDIT_INVENTORY.md).

Use these plans as the branch work reference. Record findings, changes and unresolved blockers; a plan is not a completed audit.

## Documentation

- [Core](../../../libs/core/internal/resources/docs/README.md)
- [Platform library](../../../libs/platform/internal/resources/docs/README.md)
- [Platform project](../../../projects/platform/internal/resources/docs/README.md)
- [School project](../../../projects/school/internal/resources/docs/README.md)
- [Internal tool](../../../projects/internal-tool/internal/resources/docs/README.md)
- [Deployment](../../../deployment/internal/resources/docs/README.md)
