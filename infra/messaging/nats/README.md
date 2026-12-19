# NATS

NATS is deployed as an independent private resource using the URL and authentication contract already consumed by the application release. Keep its listener off public ingress, persist JetStream data on durable storage, and set retention and capacity from measured workload requirements.

Before production use, document cluster topology, backups, credentials, TLS, storage alerts, consumer lag alerts, and recovery procedures. Do not modify application event behavior in this repository.

The local Compose configuration enables JetStream and the monitoring endpoint on the private Compose network. Client and monitoring ports bind only to loopback on the host. A local username and password are required; use URL-safe alphanumeric password material when putting credentials in the existing NATS URL setting. TLS is not configured for loopback-only local traffic. Production Coolify configuration must add approved NATS authentication, TLS, subject permissions, and private network restrictions.

