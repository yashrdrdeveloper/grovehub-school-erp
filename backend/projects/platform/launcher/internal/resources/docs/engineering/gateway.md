# Platform Gateway

Launcher constructs the shared Platform Gateway from service-owned route descriptors. It composes the six service bootstraps and their public dependencies; it does not register controller routes manually or make service-specific authorization decisions.

Each service declares canonical methods, patterns, access, exposure and security metadata through its controller route annotations. Core annotation generation emits the route descriptors. `libs/platform/bootstrap` owns the shared route/runtime contracts, and `libs/platform/gateway` implements generic registration, dispatch and middleware. Service-owned workload verifiers and identity-proof adapters remain with their services.

The Gateway validates route patterns and conflicts at construction and creates separate external and internal muxes. Platform defaults to `127.0.0.1:8080`; `GROOVEHUB_HTTP_ADDR` sets the process bind. Containers may bind `0.0.0.0` inside a private network, but the Platform port must not be published publicly. School is the browser edge and sends signed internal calls. Coolify owns live network and port publication; this repository documents the required private topology but cannot verify a deployed instance.

The School Nginx example forwards exactly `POST /integrations/restricted/webhooks/gmail` to Platform's private listener when Gmail Pub/Sub is enabled. It clears browser cookies and identity-proof/target headers and forwards only the provider credential; Integration performs provider verification and rejects requests while disabled. Container deployments replace the loopback upstream with Platform's private service name.

The request pipeline applies route metadata: Origin, route rate limit, workload verification, identity-proof adaptation, protected session authentication, declared CSRF, declared authorization, then the controller. Identity owns user sessions and route policy; Registry owns capability grants; each service owns resource authorization. Launcher owns health/readiness, application lifecycle, traffic gates and observability.

Rate limiting is process-local, per Gateway instance, bounded at 10,000 keys, keyed by route and normalized remote host without source port, and does not trust forwarded headers. Compatibility aliases share their canonical route's limit key. See the Platform [Gateway inventory](../../../../../internal/resources/docs/engineering/gateway-refactor-inventory.md) for all generated route policies and aliases.
