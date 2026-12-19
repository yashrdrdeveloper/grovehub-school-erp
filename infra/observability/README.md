# Observability

Keep Prometheus, Grafana, exporters, and alert endpoints on the operator network. Proposed coverage includes PostgreSQL host/disk/WAL/replication and pooler health, NATS storage and consumer lag, backup age/restore evidence, and application health endpoints.

Health endpoints and dashboards are not public application routes. Use separate staging and production labels and credentials. No monitoring resource is configured or exposed by this repository.

