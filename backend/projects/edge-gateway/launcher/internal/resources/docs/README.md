# Edge Gateway

The Edge Gateway is a separate process from each project Launcher. It routes HTTP by project prefix and forwards gRPC by fully qualified service name. Platform owns its route and RPC authorization; the edge router only selects the configured upstream.

## Local targets

- `EDGE_HTTP_ADDR=127.0.0.1:8000`
- `PLATFORM_HTTP_TARGET=http://127.0.0.1:8001`
- `EDGE_GRPC_ADDR` remains empty until Platform registers gRPC services.
- Configure `PLATFORM_GRPC_TARGET` together with a comma-separated `PLATFORM_GRPC_SERVICES` allowlist when those services exist.
- Set `PLATFORM_GRPC_TLS_CA_FILE` when the Platform listener uses a private certificate authority; otherwise system trust roots are used.
- A gRPC listener requires `EDGE_GRPC_TLS_CERT_FILE` and `EDGE_GRPC_TLS_KEY_FILE`; gRPC upstream connections verify TLS certificates.

HTTP `/platform/...` is forwarded to Platform with the `/platform` prefix removed. Only the shared authentication, Origin/CSRF, correlation, trace, idempotency, project/tenant, and `X-GH-Meta-*` metadata headers are forwarded. Unknown project prefixes return 404; upstream failures return 502.

The current Platform tree has no proto definitions or gRPC service registrations. The edge gRPC proxy is ready for explicit service mappings, but no Platform RPC method is routable until Platform defines and registers it. School targets are intentionally left unconfigured in this phase.

## Launcher structure

```text
launcher/internal/src/
├── bootstrap/
│   ├── bootstrap.go             # Run contract
│   ├── helpers/bootstrap.go     # HTTP and gRPC project composition
│   └── impl/bootstrap.go        # process startup orchestration
├── contracts/                   # shared config, route and process contracts
├── config/
│   └── helpers/                 # environment parsing and validation
├── constants/gateway/
│   ├── gateway.go               # Edge listener and shared gateway settings
│   └── projects/                # per-project names, prefixes and environment keys
├── gateway/
│   ├── helpers/
│   │   ├── http/                # route construction, proxy and header forwarding
│   │   └── grpc/                # service mapping, connections and metadata
│   └── impl/                    # protocol composition and connection ownership
└── server/
    ├── helpers/                 # listener binding and protocol lifecycle
    └── impl/                    # process-level server composition
```

Shared transport header names and metadata limits live in `backend/libs/core/edgegateway`. Generic environment reads live in `backend/libs/core/utils`; project-specific URL and route validation remains in the Edge Gateway configuration helpers.
