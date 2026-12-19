# Launcher Gateway — Request Behavior

The Platform Gateway routes only registered HTTP methods and patterns. Registration validates access, exposure, security metadata and `ServeMux` pattern conflicts during startup.

- **Public:** no user session is required by default. A route may still require workload/provider verification, Origin validation or a declared limit.
- **Protected:** Identity verifies the access session and injects the trusted principal. Declared Origin, CSRF and route authorization are enforced before the controller; resource ownership remains service-owned.
- **Restricted:** the route is internal-only and uses its explicitly declared workload/provider verification. Browser cookies do not authenticate workload calls, and restricted routes cannot request browser CSRF.

A denied session returns 401; Origin, CSRF, workload, proof or authorization rejection returns 403; a route limit returns 429 with `Retry-After`. Unknown paths and unsupported methods use Go `ServeMux` 404/405 responses. Restricted responses carry `Cache-Control: no-store`.

The Platform process defaults to the private upstream listener `127.0.0.1:8001`. The Edge Gateway listens on `127.0.0.1:8000` and forwards `/platform/...` requests to Platform. Container deployments can bind Platform to `0.0.0.0` inside a private network, but must not publish the Platform port publicly. Platform route policies continue to enforce public/protected access after forwarding. Coolify manages the deployed network and port publication; those live settings cannot be verified from this repository.
