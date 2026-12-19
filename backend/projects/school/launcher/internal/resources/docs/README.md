# School Launcher

The School Launcher composes Integration, Identity and Registry in one process, collects their generated restricted routes, and serves them on the private HTTP listener. The Edge Gateway strips `/school` and forwards the remaining path to this listener at `127.0.0.1:8002` by default. School currently registers no gRPC services, so the Edge Gateway's School gRPC target remains unset.

`SCHOOL_WORKLOAD_PUBLIC_KEY` is an inbound caller key allowlist. `SCHOOL_WORKLOAD_SCOPES` limits that key to the listed School route capabilities. These settings verify requests to School and do not grant Platform access. Integration uses the separate `SCHOOL_INTEGRATION_WORKLOAD_*` private key to call Platform; Platform Registry still checks that workload's live grants for the configured `SCHOOL_PLATFORM_PROJECT_ID`.

Build and test with `make build` and `make test` from this project directory. Annotation-generated source is emitted to the ignored project overlay.
