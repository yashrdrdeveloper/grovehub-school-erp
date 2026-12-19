# Networking

Use private DNS and routable private connectivity between Coolify workloads and database, NATS, and backup resources. A mounted local backup directory needs no S3 network endpoint; self-hosted MinIO does. Container DNS names do not work across unrelated hosts unless the network provides routing and name resolution.

Firewall policy should allow only required service-to-service flows. PostgreSQL, NATS, Patroni, etcd, monitoring, and health probes must not be exposed to unrestricted public ingress. Configure TLS and verify peers for remote database connections.

