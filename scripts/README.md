# Repository scripts

Scripts are grouped by the work they perform. Make targets and CI workflows call these entrypoints; reusable shell functions live in `lib/` and task-specific helpers stay beside their owning scripts.

```text
scripts/
├── backend/
│   ├── build/                 # Backend and edge-gateway builds
│   ├── format/                # Go formatter and its formatter tool
│   ├── generation/            # Annotation and entity generation entrypoints
│   ├── helpers/               # Backend startup, lock and generator helpers
│   ├── rules/
│   │   ├── database/          # Runtime role checks and grants
│   │   ├── documentation/     # Backend documentation layout rule
│   │   ├── identity/          # Identity architecture rule
│   │   ├── platform/          # Platform architecture rule and rule sources
│   │   └── projects/          # School and Internal Tool architecture rules
│   ├── runtime/               # Project-specific backend process lifecycle
│   ├── setup/                 # Backend tool setup
│   └── testing/               # Backend test runner
├── database/migrations/       # Database migration entrypoint and helpers
├── development/               # Local full-stack start, status and stop
├── frontend/{commands,runtime}/
├── identity/{admin,rbac}/     # Identity administration commands
├── infrastructure/nats/       # NATS configuration, helpers and lifecycle
├── lib/                       # Shared, project-neutral shell utilities
├── local/                     # Interactive local environment setup
├── release/                   # Artifact and contract packaging
├── swagger/                   # Swagger UI runtime
└── testing/{coverage,sanity,source_range}/
```

Keep entrypoints small and explicit. A folder owns one concern; split helpers by responsibility when they are reused or when they make an entrypoint materially easier to follow. Do not put project-specific rules in `lib/`, and do not add another wrapper layer when a Make target can call the owner entrypoint directly.

Use repository-relative paths derived from each script's location or `scripts/lib/paths.sh`; do not depend on the caller's current directory. When moving an entrypoint, update its callers in the Makefile, workflows, docs and sibling scripts in the same change.
