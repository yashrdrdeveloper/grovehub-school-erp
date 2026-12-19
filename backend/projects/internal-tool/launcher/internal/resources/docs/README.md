# Internal Tool Launcher

The Internal Tool Launcher composes the Integration service, collects its generated restricted routes, and serves them on the private HTTP listener. The Edge Gateway strips `/internal-tool` and forwards the remaining path to this listener at `127.0.0.1:8003` by default. Internal Tool currently registers no gRPC services, so the Edge Gateway's Internal Tool gRPC target remains unset.

`INTERNAL_TOOL_WORKLOAD_PUBLIC_KEY` is an inbound caller key allowlist. `INTERNAL_TOOL_WORKLOAD_SCOPES` limits that key to the listed Internal Tool route capabilities. These settings verify requests to Internal Tool and do not grant Platform access. Integration uses the separate `INTERNAL_TOOL_INTEGRATION_WORKLOAD_*` private key to call Platform; Platform Registry still checks that workload's live grants for the configured `INTERNAL_TOOL_PLATFORM_PROJECT_ID`.

Build and test with `make build` and `make test` from this project directory. Annotation-generated source is emitted to the ignored project overlay.
