# Platform Gateway

The shared middleware lives in `libs/platform/gateway`. Launcher constructs it from the route descriptors returned by the Platform service bootstraps. It does not classify routes by URL prefixes or register service handlers itself.

Each service declares route access, exposure and authorization metadata on its `@Routes` controller interfaces. The core route generator parses those declarations and emits route descriptors with the ordinary handler registrations. `libs/platform/bootstrap` owns the common runtime and route contracts.

The Gateway creates separate external and internal dispatch surfaces from the generated exposure value. Public routes are unauthenticated unless their metadata requires workload or identity proof. Protected routes require an Identity session and run the configured protected-route authorizer when requested. Restricted routes are internal-only and require workload verification when declared. CSRF checks and route limits are also driven by route metadata. Unknown and duplicate routes fail during bootstrap.

Launcher keeps the explicit ordered list of the six service bootstraps, provides each service's typed dependencies and iterates the common runtime lifecycle. Service migrations and operator commands remain in the separate operator registration contract.

The current rate limiter is process-local and keyed by the remote socket address. Forwarding headers are not trusted. The temporary Integration mail reconciliation endpoint is owned by Integration and is marked for replacement by a Communication service client when that module exists.
