# Coolify

Coolify is the deployment control plane for independent GrooveHub workloads and infrastructure resources. Live resources, domains, runtime secrets, and network memberships are configured in Coolify; this repository contains the resource map and operating guidance only.

Use private service networking for backend-to-database, backend-to-NATS, and any remote backup-storage connections. A mounted VPS backup directory does not require an object-storage endpoint. Publish only approved HTTPS ingress. Do not expose PostgreSQL, NATS, health probes, or operator endpoints publicly.

See [applications.md](applications.md) for the release-specific resource map and [secrets.md](secrets.md) for secret placement rules.

