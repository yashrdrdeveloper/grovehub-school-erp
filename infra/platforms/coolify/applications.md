# Coolify application resource map

This is a planning inventory. Resolve the target release's real ports and routes before creating Coolify resources.

| Resource | Source | Proposed role | Port/status |
|---|---|---|---|
| Edge Gateway | Existing ERP repository Edge Gateway artifact | Only public HTTP entry point; forwards by project prefix | Default listener is `127.0.0.1:8000`; configure private upstream service names in Coolify. |
| Platform backend | Existing ERP repository Platform artifact | Private API/backend | Launcher default is `127.0.0.1:8001`; current systemd override is `127.0.0.1:8080`; Edge default target is `8001`. Local env example overrides the Edge target to `8080`. |
| School backend | Existing ERP repository School artifact | Private School API/backend | Current launcher/systemd and Edge target use `8002`; older deployment docs and Vite dev proxy mention `8081`. Production frontend proxy must route through the Edge Gateway. |
| School frontend | Existing frontend workspace artifact | Public School UI | `4173` is a proposed/internal port from the infrastructure brief; production static serving must be verified. |
| Internal Tool backend | Existing ERP repository Internal Tool artifact | Restricted operations API | Current launcher/systemd and Edge target use `8003`; older deployment docs and Vite dev proxy mention `8082`. Production frontend proxy must route through the Edge Gateway. |
| Internal Tool frontend | Existing frontend workspace artifact | Restricted operations UI | `4174` is a proposed/internal port from the infrastructure brief; production static serving must be verified. |
| PostgreSQL | `databases/postgresql/` | Private database endpoint | Local compose uses loopback `54329`; production port/DNS are deployment decisions. |
| NATS | `messaging/nats/` | Private event transport | Use existing application URL contract. |
| Monitoring | `observability/` | Private operator access | No public dashboard exposure by default. |

For laptop staging, [edge-gateway.env.example](../../environments/local/edge-gateway.env.example) aligns the Platform target with its current systemd port. For Coolify, use private DNS service names and the exact exposed container port. Do not bind one container to loopback when another container needs to reach it; set the existing listener environment variable to the private service interface as approved for that deployment.

Check the exact artifact's bind address, target container port, health route, and reverse proxy behavior. The production frontend must serve built static assets and proxy same-origin API calls to the Edge Gateway while preserving the existing auth and CSRF rules.

