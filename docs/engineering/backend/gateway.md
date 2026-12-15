# Gateway: External and Internal Bridges

**Status:** Architecture standard.

## Ownership

- Core owns application-neutral workload credential signing, verification and HTTP transport. Core never imports Platform.
- Platform Gateway owns generic route registration and dispatch, session/workload middleware invocation, Origin, CSRF, identity-proof adapter invocation and rate limiting. It contains no service business rules or repository access.
- Identity owns session validity, account state, session generation, identity-proof interpretation and protected-route authorization. Registry owns workload identity and capability grants. Every service owns its resource-level authorization.
- Launcher composes the six service runtimes and owns lifecycle, health/readiness, traffic state and observability. It does not implement service authorization.

Public Gateway packages expose contracts, aliases and implementation references. Operational code is under internal implementation packages. Route annotations are the authoritative canonical declaration; generated route descriptors carry method, path, access, exposure and policy metadata.

## Route processing

The Gateway validates all routes at construction and registers separate external and internal `http.ServeMux` instances. It also validates a combined mux so cross-exposure conflicts cannot hide. Invalid patterns and conflicting wildcard registrations return errors from construction. Valid specific static routes may coexist with broader wildcard routes. Request patterns and path values come from `ServeMux`, not URL-prefix inference.

For a dispatched route, Platform applies the declared mechanisms in this order: Origin on non-restricted requests, route-scoped rate limit, workload verification, identity-proof adaptation, Identity session authentication for protected routes, declared CSRF, declared route authorization, then the controller. Stage failure stops execution. Restricted credential-bearing responses are marked `no-store`. Invalid policy combinations fail during route validation; restricted workload aliases cannot request browser CSRF.

Identity is the only owner for session credentials and protected-route policy. Gateway consumes `AccessVerifier` and the protected-route authorizer contract; it does not decode Identity tokens, name service permissions, or replace controller resource checks. Workload verification remains service-owned and must validate the operation, target and capability through Registry. A delegated actor route independently verifies the actor and workload grant, then calls the owning service policy for the exact canonical route.

## Ingress and deployment

Platform runs one private loopback listener at `127.0.0.1:8080`. School runs on `127.0.0.1:8081`; its reverse proxy is the browser edge and School issues signed workload calls to Platform. Internal Tool ingress remains separate at `127.0.0.1:8082`. The Platform dispatcher's external/internal muxes are an application boundary; the loopback bind and reverse-proxy routing rules provide the network boundary. Do not expose the combined Platform dispatcher directly to the internet or add a second public Platform port for structural symmetry.

Browser Origin and CSRF policy is enforced on the browser-facing School routes before School makes a signed internal call. Platform accepts a configured exact Origin and a same-scheme/same-port localhost development origin only when configured for loopback HTTP. Missing Origin is allowed only for GET/HEAD. Platform does not provide credentialed CORS. Restricted internal routes do not accept browser cookies as workload credentials. School registers the browser-facing OAuth callback and calls Platform through its signed restricted callback route; the generated Platform public callback descriptor remains behind the private loopback listener. Provider webhooks retain their restricted workload route and provider signature verification.

## Rate limits and observability

The Platform limiter is per Gateway instance, concurrency-safe, one-minute fixed-window, and capped at 10,000 source/route keys. It normalizes remote socket addresses without ports and does not trust forwarding headers. Aliases share their canonical rate key. The limiter is process-local defense-in-depth rather than a distributed abuse control.

Launcher logging and tracing use route templates, not raw URL paths or credentials. Authorization headers, cookies, identity proofs, OAuth tokens and request bodies are not logged by default. Health/readiness and startup/draining behavior remain Launcher-owned.

## Internal calls and verification

Typed `@Proxy` Client dispatch is in-process and does not automatically run HTTP Gateway middleware. It still must establish verified caller context and enforce capability through the existing owner contract. Do not invent a generic trusted caller or build principal identity from request fields. Local and remote Client paths must preserve equivalent authorization guarantees.

See [the generated Platform route security inventory](../../../backend/projects/platform/internal/resources/docs/engineering/gateway-refactor-inventory.md) for the canonical routes, compatibility aliases and policy metadata.
